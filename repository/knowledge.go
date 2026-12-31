package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.etcd.io/bbolt"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/util"
)

type KnowledgeRepository interface {
	SetKnowledge(int, entity.Knowledge, int) (entity.Knowledge, error)
	Knowledge(int, string, bool) ([]entity.Knowledge, error)
	Context(int) (entity.TaskContext, error)
	Show(int) (entity.TaskDetails, error)
	WriteField(int, entity.Knowledge, *int) (entity.Knowledge, error)
}

// A stale writer must re-read and reconcile the key before trying again.
type RevisionConflict struct{ Current entity.Knowledge }

func (e *RevisionConflict) Error() string {
	return fmt.Sprintf("revision conflict on %q: current revision %d by %s, value %q, ref %q", e.Current.Key, e.Current.Revision, e.Current.Author, e.Current.Value, e.Current.Ref)
}

var (
	knowledgeBucket   = []byte("Knowledge")
	resolutionsBucket = []byte("QuestionResolutions")
)

func taskBucket(tx *bbolt.Tx, name, key []byte) *bbolt.Bucket {
	if root := tx.Bucket(name); root != nil {
		return root.Bucket(key)
	}
	return nil
}

func makeTaskBucket(tx *bbolt.Tx, name, key []byte) (*bbolt.Bucket, error) {
	root, err := tx.CreateBucketIfNotExists(name)
	if err != nil {
		return nil, err
	}
	return root.CreateBucketIfNotExists(key)
}

func putJSON(b *bbolt.Bucket, key []byte, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return b.Put(key, data)
}

// A sub-bucket per key keeps the latest lookup independent of history length.
func (tr *BoltTaskRepository) SetKnowledge(id int, entry entity.Knowledge, expect int) (entity.Knowledge, error) {
	entry.Removed = false
	return tr.writeField(id, entry, nil, &expect)
}

func (tr *BoltTaskRepository) WriteField(id int, entry entity.Knowledge, expect *int) (entity.Knowledge, error) {
	return tr.writeField(id, entry, expect, nil)
}

func (tr *BoltTaskRepository) writeField(id int, entry entity.Knowledge, taskRev, keyRev *int) (entity.Knowledge, error) {
	if entry.Removed {
		entry.Value, entry.Ref = "", ""
	}
	if entry.Author == "" || entry.Key == "" || (!entry.Removed && entry.Value == "" && entry.Ref == "") {
		return entity.Knowledge{}, errors.New("knowledge requires an author, key and value or reference")
	}
	err := tr.DB.Update(func(tx *bbolt.Tx) error {
		key := util.Itob(id)
		if tx.Bucket([]byte("Task")).Get(key) == nil {
			return ErrTaskNotFound
		}
		if err := advanceTask(tx, id, taskRev); err != nil {
			return err
		}
		task, err := makeTaskBucket(tx, knowledgeBucket, key)
		if err != nil {
			return err
		}
		history, err := task.CreateBucketIfNotExists([]byte(entry.Key))
		if err != nil {
			return err
		}
		current := entity.Knowledge{Key: entry.Key}
		if _, last := history.Cursor().Last(); last != nil {
			if err := json.Unmarshal(last, &current); err != nil {
				return err
			}
		}
		if current.Removed {
			current = entity.Knowledge{Key: entry.Key}
		}
		if entry.Removed && current.Revision == 0 {
			return fmt.Errorf("field %q not found", entry.Key)
		}
		if keyRev != nil && current.Revision != *keyRev {
			return &RevisionConflict{Current: current}
		}
		entry.Revision = tx.ID()
		entry.UpdatedAt = time.Now().UTC()
		entry.ValueBytes = 0
		return putJSON(history, util.Itob(entry.Revision), entry)
	})
	if err != nil {
		return entity.Knowledge{}, err
	}
	return entry, nil
}

func readKnowledge(tx *bbolt.Tx, key []byte, filter string, history bool) ([]entity.Knowledge, error) {
	entries := []entity.Knowledge{}
	bucket := taskBucket(tx, knowledgeBucket, key)
	if bucket == nil {
		return entries, nil
	}
	add := func(_, data []byte) error {
		var item entity.Knowledge
		if err := json.Unmarshal(data, &item); err != nil {
			return err
		}
		if history || !item.Removed {
			entries = append(entries, item)
		}
		return nil
	}
	err := bucket.ForEach(func(name, _ []byte) error {
		if filter != "" && filter != string(name) {
			return nil
		}
		versions := bucket.Bucket(name)
		if history {
			return versions.ForEach(add)
		}
		return add(versions.Cursor().Last())
	})
	return entries, err
}

func (tr *BoltTaskRepository) Knowledge(id int, filter string, history bool) ([]entity.Knowledge, error) {
	var entries []entity.Knowledge
	err := tr.DB.View(func(tx *bbolt.Tx) error {
		key := util.Itob(id)
		if tx.Bucket([]byte("Task")).Get(key) == nil {
			return ErrTaskNotFound
		}
		var err error
		entries, err = readKnowledge(tx, key, filter, history)
		return err
	})
	return entries, err
}

func (tr *BoltTaskRepository) Context(id int) (entity.TaskContext, error) {
	details, dbRevision, err := tr.details(id, false)
	if err != nil {
		return entity.TaskContext{}, err
	}
	for i := range details.Fields {
		item := &details.Fields[i]
		if size := len(item.Value); size > 512 {
			item.ValueBytes = size
			item.Value = ""
		}
	}
	return entity.TaskContext{
		TaskID: id, Title: details.Task.Title, Status: details.Task.Status.String(),
		Knowledge: details.Fields, Thread: details.Thread, NextRevision: dbRevision,
	}, nil
}

func (tr *BoltTaskRepository) Show(id int) (entity.TaskDetails, error) {
	details, _, err := tr.details(id, true)
	return details, err
}

func (tr *BoltTaskRepository) details(id int, countMessages bool) (entity.TaskDetails, int, error) {
	var result entity.TaskDetails
	var dbRevision int
	err := tr.DB.View(func(tx *bbolt.Tx) error {
		key := util.Itob(id)
		data := tx.Bucket([]byte("Task")).Get(key)
		if data == nil {
			return ErrTaskNotFound
		}
		if err := json.Unmarshal(data, &result.Task); err != nil {
			return err
		}
		var err error
		result.Fields, err = readKnowledge(tx, key, "", false)
		if err != nil {
			return err
		}
		result.Thread, err = threadState(tx, key)
		if err != nil {
			return err
		}
		if countMessages {
			if b := taskBucket(tx, threadsBucket, key); b != nil {
				result.MessageCount = b.Stats().KeyN
			}
		}
		dbRevision = tx.ID()
		result.Revision, err = taskRevision(tx, key)
		return err
	})
	return result, dbRevision, err
}
