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
	ResolveQuestion(uint64, entity.Resolution) (entity.Message, error)
	Context(int) (entity.TaskContext, error)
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
	if entry.Author == "" || entry.Key == "" || (entry.Value == "" && entry.Ref == "") {
		return entity.Knowledge{}, errors.New("knowledge requires an author, key and value or reference")
	}
	err := tr.DB.Update(func(tx *bbolt.Tx) error {
		key := util.Itob(id)
		if tx.Bucket([]byte("Task")).Get(key) == nil {
			return ErrTaskNotFound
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
		if current.Revision != expect {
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
		entries = append(entries, item)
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

func (tr *BoltTaskRepository) ResolveQuestion(id uint64, r entity.Resolution) (entity.Message, error) {
	var m entity.Message
	if r.Author == "" {
		return m, errors.New("resolution requires an author")
	}
	err := tr.DB.Update(func(tx *bbolt.Tx) error {
		threads := tx.Bucket(threadsBucket)
		if threads != nil {
			// Global IDs also cover questions from before resolution support.
			c := threads.Cursor()
			for k, _ := c.First(); k != nil; k, _ = c.Next() {
				data := threads.Bucket(k).Get(messageKey(id))
				if data == nil {
					continue
				}
				if err := json.Unmarshal(data, &m); err != nil {
					return err
				}
				if m.Kind != "question" {
					return fmt.Errorf("message #%d is not a question", id)
				}
				resolved, err := makeTaskBucket(tx, resolutionsBucket, k)
				if err != nil {
					return err
				}
				if resolved.Get(messageKey(id)) != nil {
					return fmt.Errorf("question #%d already resolved", id)
				}
				r.ResolvedAt = time.Now().UTC()
				m.Resolution = &r
				return putJSON(resolved, messageKey(id), r)
			}
		}
		return fmt.Errorf("question #%d not found", id)
	})
	return m, err
}

func (tr *BoltTaskRepository) Context(id int) (entity.TaskContext, error) {
	var snapshot entity.TaskContext
	err := tr.DB.View(func(tx *bbolt.Tx) error {
		key := util.Itob(id)
		data := tx.Bucket([]byte("Task")).Get(key)
		if data == nil {
			return ErrTaskNotFound
		}
		var task entity.Task
		if err := json.Unmarshal(data, &task); err != nil {
			return err
		}
		entries, err := readKnowledge(tx, key, "", false)
		if err != nil {
			return err
		}
		for i := range entries {
			if size := len(entries[i].Value); size > 512 {
				entries[i].ValueBytes = size
				entries[i].Value = ""
			}
		}
		questions := []entity.Message{}
		if thread := taskBucket(tx, threadsBucket, key); thread != nil {
			resolved := taskBucket(tx, resolutionsBucket, key)
			err := thread.ForEach(func(k, data []byte) error {
				if resolved != nil && resolved.Get(k) != nil {
					return nil
				}
				var msg entity.Message
				if err := json.Unmarshal(data, &msg); err != nil {
					return err
				}
				if msg.Kind == "question" {
					questions = append(questions, msg)
				}
				return nil
			})
			if err != nil {
				return err
			}
		}
		// The committed transaction ID covers status changes and non-message writes.
		snapshot = entity.TaskContext{TaskID: id, Title: task.Title, Status: task.Status.String(), Knowledge: entries, OpenQuestions: questions, NextRevision: tx.ID()}
		if b := taskBucket(tx, verificationBucket, key); b != nil {
			v, err := loadVerification(b)
			if err != nil {
				return err
			}
			snapshot.Verification = &v
		}
		return nil
	})
	return snapshot, err
}
