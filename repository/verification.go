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

type VerificationRepository interface {
	Share(int, entity.Team) (entity.Verification, error)
	Submit(int, string, string, string) (entity.Verification, error)
	Verify(int, entity.Evidence) (entity.Verification, error)
	EvidenceHistory(int) ([]entity.Evidence, error)
	CompleteVerified(int, string) (entity.Verification, error)
}

var (
	verificationBucket = []byte("TaskVerification")
	teamKey            = []byte("team")
	evidenceKey        = []byte("evidence")
)

func loadVerification(b *bbolt.Bucket) (entity.Verification, error) {
	var v entity.Verification
	if err := json.Unmarshal(b.Get(teamKey), &v.Team); err != nil {
		return v, err
	}
	v.State = "pending"
	if h := b.Bucket(evidenceKey); h != nil {
		_, raw := h.Cursor().Last()
		if err := json.Unmarshal(raw, &v.Latest); err != nil {
			return v, err
		}
		v.State = v.Latest.Result
		if v.Check(*v.Latest) != nil {
			v.State = "stale"
		}
	}
	return v, nil
}

func (tr *BoltTaskRepository) Share(id int, team entity.Team) (entity.Verification, error) {
	if err := team.Validate(); err != nil {
		return entity.Verification{}, err
	}
	for name, sha := range team.Repos {
		if name == "" || sha != "" {
			return entity.Verification{}, errors.New("share requires repository names without revisions")
		}
	}
	err := tr.DB.Update(func(tx *bbolt.Tx) error {
		key := util.Itob(id)
		if _, err := openTask(tx, key); err != nil {
			return err
		}
		if taskBucket(tx, verificationBucket, key) != nil {
			return errors.New("task already shared")
		}
		b, err := makeTaskBucket(tx, verificationBucket, key)
		if err != nil {
			return err
		}
		team.Revision = tx.ID()
		return putJSON(b, teamKey, team)
	})
	return entity.Verification{Team: team, State: "pending"}, err
}

func openTask(tx *bbolt.Tx, key []byte) (entity.Task, error) {
	var t entity.Task
	data := tx.Bucket([]byte("Task")).Get(key)
	if data == nil {
		return t, ErrTaskNotFound
	}
	if err := json.Unmarshal(data, &t); err != nil {
		return t, err
	}
	if t.Status == entity.TaskStatusDone {
		return t, errors.New("reopen the completed task before changing verification")
	}
	return t, nil
}

// Check the task and current evidence under the same lock as the write.
func (tr *BoltTaskRepository) changeVerification(id int, change func(*bbolt.Bucket, entity.Task, entity.Verification) error) (entity.Verification, error) {
	var result entity.Verification
	err := tr.DB.Update(func(tx *bbolt.Tx) error {
		key := util.Itob(id)
		t, err := openTask(tx, key)
		if err != nil {
			return err
		}
		b := taskBucket(tx, verificationBucket, key)
		if b == nil {
			return errors.New("task is not shared")
		}
		v, err := loadVerification(b)
		if err != nil {
			return err
		}
		if err := change(b, t, v); err != nil {
			return err
		}
		result, err = loadVerification(b)
		return err
	})
	return result, err
}

func (tr *BoltTaskRepository) Submit(id int, actor, sha, expected string) (entity.Verification, error) {
	if !entity.ValidCommit(sha) {
		return entity.Verification{}, errors.New("submit a full Git commit ID")
	}
	return tr.changeVerification(id, func(b *bbolt.Bucket, _ entity.Task, v entity.Verification) error {
		previous, ok := v.Repos[actor]
		if !ok {
			return fmt.Errorf("%s does not own a code repository on this task", actor)
		}
		if previous == sha {
			return nil
		}
		if previous != expected {
			return fmt.Errorf("submission conflict for %s: current revision %q", actor, previous)
		}
		v.Repos[actor] = sha
		v.Revision = b.Tx().ID()
		return putJSON(b, teamKey, v.Team)
	})
}

func (tr *BoltTaskRepository) Verify(id int, e entity.Evidence) (entity.Verification, error) {
	return tr.changeVerification(id, func(b *bbolt.Bucket, _ entity.Task, v entity.Verification) error {
		e.TeamRevision = v.Revision
		if err := v.Check(e); err != nil {
			return err
		}
		e.RecordedAt = time.Now().UTC()
		history, err := b.CreateBucketIfNotExists(evidenceKey)
		if err != nil {
			return err
		}
		return putJSON(history, util.Itob(b.Tx().ID()), e)
	})
}

func (tr *BoltTaskRepository) EvidenceHistory(id int) ([]entity.Evidence, error) {
	history := []entity.Evidence{}
	err := tr.DB.View(func(tx *bbolt.Tx) error {
		b := taskBucket(tx, verificationBucket, util.Itob(id))
		if b == nil {
			return errors.New("task is not shared")
		}
		records := b.Bucket(evidenceKey)
		if records == nil {
			return nil
		}
		return records.ForEach(func(_, data []byte) error {
			var e entity.Evidence
			if err := json.Unmarshal(data, &e); err != nil {
				return err
			}
			history = append(history, e)
			return nil
		})
	})
	return history, err
}

func (tr *BoltTaskRepository) CompleteVerified(id int, actor string) (entity.Verification, error) {
	return tr.changeVerification(id, func(b *bbolt.Bucket, t entity.Task, v entity.Verification) error {
		if actor != v.Coordinator {
			return fmt.Errorf("only coordinator %s can close this task", v.Coordinator)
		}
		if err := v.CanClose(); err != nil {
			return err
		}
		t.Status = entity.TaskStatusDone
		t.UpdatedAt = time.Now()
		return putJSON(b.Tx().Bucket([]byte("Task")), util.Itob(id), t)
	})
}

// Legacy commands may reopen a shared task, but cannot bypass verification.
func checkStatus(tx *bbolt.Tx, t entity.Task, next entity.TaskStatus) error {
	b := taskBucket(tx, verificationBucket, util.Itob(t.ID))
	if b == nil {
		return nil
	}
	if next == entity.TaskStatusDone {
		return fmt.Errorf("shared task %d requires tsk done %d --verified", t.ID, t.ID)
	}
	if t.Status == entity.TaskStatusDone {
		v, err := loadVerification(b)
		if err != nil {
			return err
		}
		v.Revision = tx.ID()
		return putJSON(b, teamKey, v.Team)
	}
	return nil
}
