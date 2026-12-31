package repository

import (
	"cmp"
	"encoding/binary"
	"encoding/json"
	"math"
	"slices"
	"time"

	"go.etcd.io/bbolt"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/util"
)

var threadsBucket = []byte("TaskThreads")

// Read discussions written before optional labels replaced the kind field.
func decodeMessage(data []byte, m *entity.Message) error {
	record := struct {
		*entity.Message
		Kind string `json:"kind"`
	}{Message: m}
	if err := json.Unmarshal(data, &record); err != nil {
		return err
	}
	if len(m.To) > 0 {
		m.Mentions = m.To
	}
	if m.Label == "" && record.Kind != "message" {
		m.Label = record.Kind
	}
	return nil
}

type MessageFilter struct {
	After uint64
	Label string
}

type MessageRepository interface {
	PostMessage(entity.Message) (entity.Message, error)
	Thread(int, MessageFilter, bool) (entity.Thread, error)
	Inbox(string, MessageFilter) ([]entity.Message, error)
	ResolveThread(int, string, *uint64) (entity.ThreadState, error)
	ResolveDiscussion(int, string, *int) (entity.DiscussionResult, error)
}

func messageKey(id uint64) []byte {
	return binary.BigEndian.AppendUint64(nil, id)
}

func (tr *BoltTaskRepository) PostMessage(m entity.Message) (entity.Message, error) {
	err := tr.DB.Update(func(tx *bbolt.Tx) error {
		key := util.Itob(m.TaskID)
		if tx.Bucket([]byte("Task")).Get(key) == nil {
			return ErrTaskNotFound
		}
		if err := advanceTask(tx, m.TaskID, nil); err != nil {
			return err
		}
		threads, err := tx.CreateBucketIfNotExists(threadsBucket)
		if err != nil {
			return err
		}
		thread, err := threads.CreateBucketIfNotExists(key)
		if err != nil {
			return err
		}
		state, err := threadState(tx, key)
		if err != nil {
			return err
		}
		m.To, m.ReplyTo, m.Resolution = nil, 0, nil
		m.Mentions = entity.Mentions(m.Body)
		m.ID, err = threads.NextSequence()
		if err != nil {
			return err
		}
		m.CreatedAt = time.Now().UTC()
		next, err := advanceThread(tx, key, state, opening(m))
		if err != nil {
			return err
		}
		m.Revision = next.Revision
		return putJSON(thread, messageKey(m.ID), m)
	})
	if err != nil {
		return entity.Message{}, err
	}
	return m, nil
}

func (tr *BoltTaskRepository) Thread(id int, filter MessageFilter, history bool) (entity.Thread, error) {
	result := entity.Thread{TaskID: id, Messages: []entity.Message{}}
	err := tr.DB.View(func(tx *bbolt.Tx) error {
		key := util.Itob(id)
		if tx.Bucket([]byte("Task")).Get(key) == nil {
			return ErrTaskNotFound
		}
		var err error
		result.ThreadState, err = threadState(tx, key)
		if err != nil {
			return err
		}
		if history {
			result.StatusHistory, err = threadHistory(tx, key)
			if err != nil {
				return err
			}
		}
		return readMessages(tx, key, filter, "", &result.Messages)
	})
	return result, err
}

func (tr *BoltTaskRepository) Inbox(actor string, filter MessageFilter) ([]entity.Message, error) {
	messages := []entity.Message{}
	err := tr.DB.View(func(tx *bbolt.Tx) error {
		threads := tx.Bucket(threadsBucket)
		if threads == nil || filter.After >= threads.Sequence() {
			return nil
		}
		return threads.ForEach(func(key, _ []byte) error {
			return readMessages(tx, key, filter, actor, &messages)
		})
	})
	if err != nil {
		return nil, err
	}
	slices.SortFunc(messages, func(a, b entity.Message) int { return cmp.Compare(a.ID, b.ID) })
	return messages, nil
}

func readMessages(tx *bbolt.Tx, key []byte, filter MessageFilter, recipient string, messages *[]entity.Message) error {
	thread := taskBucket(tx, threadsBucket, key)
	if thread == nil || filter.After == math.MaxUint64 {
		return nil
	}
	resolved := taskBucket(tx, resolutionsBucket, key)
	cursor := thread.Cursor()
	for k, v := cursor.Seek(messageKey(filter.After + 1)); k != nil; k, v = cursor.Next() {
		var m entity.Message
		if err := decodeMessage(v, &m); err != nil {
			return err
		}
		if filter.Label != "" && filter.Label != m.Label {
			continue
		}
		if recipient != "" && !slices.Contains(m.Mentions, recipient) {
			continue
		}
		if resolved != nil && m.Label == "question" {
			if data := resolved.Get(k); data != nil {
				if err := json.Unmarshal(data, &m.Resolution); err != nil {
					return err
				}
			}
		}
		*messages = append(*messages, m)
	}
	return nil
}

func deleteTaskData(tx *bbolt.Tx, key []byte) error {
	if b := tx.Bucket(taskRevisions); b != nil {
		if err := b.Delete(key); err != nil {
			return err
		}
	}
	for _, name := range [][]byte{threadsBucket, historyBucket, knowledgeBucket, resolutionsBucket} {
		if taskBucket(tx, name, key) != nil {
			if err := tx.Bucket(name).DeleteBucket(key); err != nil {
				return err
			}
		}
	}
	return nil
}
