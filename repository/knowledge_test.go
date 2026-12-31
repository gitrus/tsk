package repository_test

import (
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.etcd.io/bbolt"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/repository"
)

func taskStore(t *testing.T) *repository.BoltTaskRepository {
	t.Helper()
	db, err := bbolt.Open(filepath.Join(t.TempDir(), "test.db"), 0600, nil)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	store, err := repository.NewBoltTaskRepository(db)
	require.NoError(t, err)

	_, err = store.CreateTask("Task", entity.TaskPriorityLow, entity.TaskStatusTodo, time.Time{}, "original note")
	require.NoError(t, err)
	return store
}

func TestSnapshotDuringContendedWrites(t *testing.T) {
	s := taskStore(t)
	first, err := s.SetKnowledge(1, entity.Knowledge{Key: "api", Value: "v1", Author: "api"}, 0)
	require.NoError(t, err)
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, actor := range []string{"astra", "opus"} {
		wg.Go(func() {
			_, err := s.SetKnowledge(1, entity.Knowledge{Key: "api", Value: actor, Author: actor}, first.Revision)
			errs <- err
		})
	}
	for range 20 {
		ctx, err := s.Context(1)
		require.NoError(t, err)
		require.Len(t, ctx.Knowledge, 1)
		require.Equal(t, ctx.NextRevision, ctx.Knowledge[0].Revision)
	}
	wg.Wait()
	a, b := <-errs, <-errs
	if b == nil {
		a, b = b, a
	}
	require.NoError(t, a)
	var conflict *repository.RevisionConflict
	require.ErrorAs(t, b, &conflict)
	ctx, err := s.Context(1)
	require.NoError(t, err)
	require.Equal(t, ctx.Knowledge[0], conflict.Current)
}

func TestOneTaskRevisionAllowsOneWriter(t *testing.T) {
	s := taskStore(t)
	task, err := s.Show(1)
	require.NoError(t, err)
	done := make(chan error, 1)
	go func() {
		_, err := s.WriteField(1, entity.Knowledge{Key: "room", Value: "B", Author: "lee"}, &task.Revision)
		done <- err
	}()
	_, _, editErr := s.UpdateTaskChecked(1, entity.Task{Title: "Changed"}, &task.Revision)
	fieldErr := <-done
	after, err := s.Show(1)
	require.NoError(t, err)
	var conflict *repository.TaskConflict
	if editErr == nil {
		require.ErrorAs(t, fieldErr, &conflict)
		require.Empty(t, after.Fields)
		require.Equal(t, "Changed", after.Task.Title)
	} else {
		require.NoError(t, fieldErr)
		require.ErrorAs(t, editErr, &conflict)
		require.Len(t, after.Fields, 1)
		require.Equal(t, task.Task.Title, after.Task.Title)
	}
	require.Equal(t, after.Revision, conflict.Revision)
}

func TestExistingTaskWithoutRevision(t *testing.T) {
	s := taskStore(t)
	require.NoError(t, s.DB.Update(func(tx *bbolt.Tx) error {
		return tx.DeleteBucket([]byte("TaskRevisions"))
	}))
	old, err := s.Show(1)
	require.NoError(t, err)
	require.Zero(t, old.Revision)
	field := entity.Knowledge{Key: "room", Value: "B", Author: "lee"}
	saved, err := s.WriteField(1, field, &old.Revision)
	require.NoError(t, err)
	require.Positive(t, saved.Revision)
	_, err = s.WriteField(1, field, &old.Revision)
	var conflict *repository.TaskConflict
	require.ErrorAs(t, err, &conflict)
	require.Equal(t, saved.Revision, conflict.Revision)
	after, err := s.Show(1)
	require.NoError(t, err)
	require.Equal(t, old.Task, after.Task)
	require.Equal(t, saved.Revision, after.Revision)
}
