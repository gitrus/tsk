package repository

import (
	"cmp"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"go.etcd.io/bbolt"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/util"
)

var threadsBucket = []byte("TaskThreads")

type MessageFilter struct {
	TaskID    int
	Recipient string
	After     uint64
	Kind      string
}

type MessageRepository interface {
	PostMessage(entity.Message) (entity.Message, error)
	Messages(MessageFilter) ([]entity.Message, error)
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
		threads, err := tx.CreateBucketIfNotExists(threadsBucket)
		if err != nil {
			return err
		}
		thread, err := threads.CreateBucketIfNotExists(key)
		if err != nil {
			return err
		}
		if m.ReplyTo != 0 {
			data := thread.Get(messageKey(m.ReplyTo))
			if data == nil {
				return fmt.Errorf("message #%d not found on task %d", m.ReplyTo, m.TaskID)
			}
			if len(m.To) == 0 {
				var parent entity.Message
				if err := json.Unmarshal(data, &parent); err != nil {
					return err
				}
				m.To = []string{parent.Author}
			}
		}
		m.ID, err = threads.NextSequence()
		if err != nil {
			return err
		}
		m.CreatedAt = time.Now().UTC()
		data, err := json.Marshal(m)
		if err != nil {
			return err
		}
		return thread.Put(messageKey(m.ID), data)
	})
	if err != nil {
		return entity.Message{}, err
	}
	return m, nil
}

func (tr *BoltTaskRepository) Messages(filter MessageFilter) ([]entity.Message, error) {
	messages := []entity.Message{}
	err := tr.DB.View(func(tx *bbolt.Tx) error {
		threads := tx.Bucket(threadsBucket)
		if filter.TaskID != 0 && tx.Bucket([]byte("Task")).Get(util.Itob(filter.TaskID)) == nil {
			return ErrTaskNotFound
		}
		if threads == nil || filter.After >= threads.Sequence() {
			return nil
		}

		read := func(key, _ []byte) error {
			thread := threads.Bucket(key)
			if thread == nil {
				return nil
			}
			resolved := taskBucket(tx, resolutionsBucket, key)
			cursor := thread.Cursor()
			for k, v := cursor.Seek(messageKey(filter.After + 1)); k != nil; k, v = cursor.Next() {
				var m entity.Message
				if err := json.Unmarshal(v, &m); err != nil {
					return err
				}
				if filter.Kind != "" && filter.Kind != m.Kind {
					continue
				}
				if filter.Recipient != "" && !slices.Contains(m.To, filter.Recipient) {
					continue
				}
				if resolved != nil && m.Kind == "question" {
					if data := resolved.Get(k); data != nil {
						if err := json.Unmarshal(data, &m.Resolution); err != nil {
							return err
						}
					}
				}
				messages = append(messages, m)
			}
			return nil
		}
		if filter.TaskID != 0 {
			return read(util.Itob(filter.TaskID), nil)
		}
		return threads.ForEach(read)
	})
	if err != nil {
		return nil, err
	}
	if filter.TaskID == 0 {
		slices.SortFunc(messages, func(a, b entity.Message) int { return cmp.Compare(a.ID, b.ID) })
	}
	return messages, nil
}

func deleteTaskData(tx *bbolt.Tx, key []byte) error {
	for _, name := range [][]byte{threadsBucket, knowledgeBucket, resolutionsBucket, verificationBucket} {
		if taskBucket(tx, name, key) != nil {
			if err := tx.Bucket(name).DeleteBucket(key); err != nil {
				return err
			}
		}
	}
	return nil
}
