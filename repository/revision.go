package repository

import (
	"encoding/binary"
	"errors"
	"fmt"

	"go.etcd.io/bbolt"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/util"
)

var taskRevisions = []byte("TaskRevisions")

type TaskConflict struct {
	ID       int `json:"id"`
	Revision int `json:"revision"`
}

func (e *TaskConflict) Error() string {
	return fmt.Sprintf("task %d changed: current revision %d", e.ID, e.Revision)
}

// Tasks created before revision tracking start at zero until their first change.
func taskRevision(tx *bbolt.Tx, key []byte) (int, error) {
	if b := tx.Bucket(taskRevisions); b != nil {
		if data := b.Get(key); data != nil {
			if len(data) != 8 {
				return 0, errors.New("invalid stored task revision")
			}
			return int(binary.BigEndian.Uint64(data)), nil
		}
	}
	return 0, nil
}

// Store the last transaction that touched this task. Other tasks can advance
// the database transaction ID without invalidating this task's revision.
func advanceTask(tx *bbolt.Tx, id int, expect *int) error {
	key := util.Itob(id)
	if expect != nil {
		current, err := taskRevision(tx, key)
		if err != nil {
			return err
		}
		if current != *expect {
			return &TaskConflict{ID: id, Revision: current}
		}
	}
	b, err := tx.CreateBucketIfNotExists(taskRevisions)
	if err != nil {
		return err
	}
	return b.Put(key, binary.BigEndian.AppendUint64(nil, uint64(tx.ID())))
}

func saveTask(tx *bbolt.Tx, task entity.Task, expect *int) error {
	if err := advanceTask(tx, task.ID, expect); err != nil {
		return err
	}
	return putJSON(tx.Bucket([]byte("Task")), util.Itob(task.ID), task)
}
