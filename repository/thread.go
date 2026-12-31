package repository

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.etcd.io/bbolt"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/util"
)

var historyBucket = []byte("ThreadStatusHistory")

type ThreadConflict struct{ Current entity.ThreadState }

func (e *ThreadConflict) Error() string {
	return fmt.Sprintf("thread changed: current revision %d (%s)", e.Current.Revision, e.Current.Status)
}

// The first message opens the thread. Only later transitions need separate records.
func threadState(tx *bbolt.Tx, key []byte) (entity.ThreadState, error) {
	messages := taskBucket(tx, threadsBucket, key)
	if messages == nil {
		return entity.ThreadState{}, nil
	}
	state := entity.ThreadState{Status: entity.ThreadOpen, Revision: messages.Sequence()}
	if state.Revision == 0 {
		// Older threads have no per-thread sequence. Seed it without rewriting messages.
		last, _ := messages.Cursor().Last()
		if last == nil {
			return entity.ThreadState{}, nil
		}
		if len(last) != 8 {
			return entity.ThreadState{}, errors.New("invalid stored message ID")
		}
		state.Revision = binary.BigEndian.Uint64(last)
	}
	if changes := taskBucket(tx, historyBucket, key); changes != nil {
		_, data := changes.Cursor().Last()
		var change entity.ThreadChange
		if err := json.Unmarshal(data, &change); err != nil {
			return entity.ThreadState{}, err
		}
		state.Status = change.Status
	}
	return state, nil
}

func threadHistory(tx *bbolt.Tx, key []byte) ([]entity.ThreadChange, error) {
	history := []entity.ThreadChange{}
	messages := taskBucket(tx, threadsBucket, key)
	if messages == nil {
		return history, nil
	}
	_, data := messages.Cursor().First()
	if data == nil {
		return history, nil
	}
	var first entity.Message
	if err := decodeMessage(data, &first); err != nil {
		return nil, err
	}
	history = append(history, opening(first))
	changes := taskBucket(tx, historyBucket, key)
	if changes == nil {
		return history, nil
	}
	err := changes.ForEach(func(_, data []byte) error {
		var change entity.ThreadChange
		if err := json.Unmarshal(data, &change); err != nil {
			return err
		}
		history = append(history, change)
		return nil
	})
	return history, err
}

func opening(m entity.Message) entity.ThreadChange {
	return entity.ThreadChange{Status: entity.ThreadOpen, Actor: m.Author, At: m.CreatedAt, MessageID: m.ID}
}

// Advance on every post or resolution, even if the status stays open.
func advanceThread(tx *bbolt.Tx, key []byte, state entity.ThreadState, change entity.ThreadChange) (entity.ThreadState, error) {
	next := entity.ThreadState{Status: change.Status, Revision: state.Revision + 1}
	if err := taskBucket(tx, threadsBucket, key).SetSequence(next.Revision); err != nil {
		return entity.ThreadState{}, err
	}
	if state.Status != "" && state.Status != change.Status {
		changes, err := makeTaskBucket(tx, historyBucket, key)
		if err != nil {
			return entity.ThreadState{}, err
		}
		if err := putJSON(changes, messageKey(next.Revision), change); err != nil {
			return entity.ThreadState{}, err
		}
	}
	return next, nil
}

func (tr *BoltTaskRepository) ResolveThread(id int, actor string, expect *uint64) (entity.ThreadState, error) {
	result, err := tr.resolve(id, actor, nil, expect)
	return result.Thread, err
}

func (tr *BoltTaskRepository) ResolveDiscussion(id int, actor string, expect *int) (entity.DiscussionResult, error) {
	return tr.resolve(id, actor, expect, nil)
}

func (tr *BoltTaskRepository) resolve(id int, actor string, taskRev *int, threadRev *uint64) (entity.DiscussionResult, error) {
	var result entity.DiscussionResult
	if actor == "" {
		return result, errors.New("resolution requires an actor")
	}
	err := tr.DB.Update(func(tx *bbolt.Tx) error {
		key := util.Itob(id)
		if tx.Bucket([]byte("Task")).Get(key) == nil {
			return ErrTaskNotFound
		}
		if err := advanceTask(tx, id, taskRev); err != nil {
			return err
		}
		state, err := threadState(tx, key)
		if err != nil {
			return err
		}
		if state.Status == "" {
			return errors.New("thread has no messages")
		}
		if threadRev != nil && *threadRev != state.Revision {
			return &ThreadConflict{Current: state}
		}
		if state.Status == entity.ThreadResolved {
			return errors.New("thread already resolved")
		}
		change := entity.ThreadChange{Status: entity.ThreadResolved, Actor: actor, At: time.Now().UTC()}
		result.Revision = tx.ID()
		result.Thread, err = advanceThread(tx, key, state, change)
		return err
	})
	return result, err
}
