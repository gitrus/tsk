package repository_test

import (
	"testing"

	"go.etcd.io/bbolt"

	"github.com/kakengloh/tsk/util"

	"github.com/stretchr/testify/require"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/repository"
)

func TestPostRacingResolutionLeavesThreadOpen(t *testing.T) {
	store := taskStore(t)
	post := entity.Message{TaskID: 1, Author: "sam", Body: "Update"}
	first, err := store.PostMessage(post)
	require.NoError(t, err)
	result := make(chan error, 1)
	go func() {
		_, err := store.ResolveThread(1, "lee", &first.Revision)
		result <- err
	}()
	_, err = store.PostMessage(post)
	require.NoError(t, err)
	resolveErr := <-result
	thread, err := store.Thread(1, repository.MessageFilter{}, true)
	require.NoError(t, err)
	require.Equal(t, "open", thread.Status)
	require.Len(t, thread.Messages, 2)
	if resolveErr == nil {
		require.Len(t, thread.StatusHistory, 3)
		require.Equal(t, uint64(3), thread.Revision)
	} else {
		var conflict *repository.ThreadConflict
		require.ErrorAs(t, resolveErr, &conflict)
		require.Equal(t, thread.ThreadState, conflict.Current)
		require.Len(t, thread.StatusHistory, 1)
		require.Equal(t, uint64(2), thread.Revision)
	}
}

func TestLegacyThreadKeepsQuestionMetadata(t *testing.T) {
	store := taskStore(t)
	require.NoError(t, store.DB.Update(func(tx *bbolt.Tx) error {
		threads, err := tx.CreateBucket([]byte("TaskThreads"))
		if err != nil {
			return err
		}
		if err := threads.SetSequence(9); err != nil {
			return err
		}
		messages, err := threads.CreateBucket(util.Itob(1))
		if err != nil {
			return err
		}
		if err := messages.Put(util.Itob(9), []byte(`{"id":9,"task_id":1,"author":"lee","kind":"question","to":["sam"],"body":"Ready?","created_at":"2025-01-01T10:00:00Z"}`)); err != nil {
			return err
		}
		resolutions, err := tx.CreateBucket([]byte("QuestionResolutions"))
		if err != nil {
			return err
		}
		answers, err := resolutions.CreateBucket(util.Itob(1))
		if err != nil {
			return err
		}
		return answers.Put(util.Itob(9), []byte(`{"author":"sam","ref":"notes"}`))
	}))
	inbox, err := store.Inbox("sam", repository.MessageFilter{})
	require.NoError(t, err)
	require.Len(t, inbox, 1)
	require.Equal(t, "Ready?", inbox[0].Body)
	require.NotNil(t, inbox[0].Resolution)
	require.Equal(t, "notes", inbox[0].Resolution.Ref)
	ctx, err := store.Context(1)
	require.NoError(t, err)
	require.Equal(t, "open", ctx.Thread.Status)
	_, err = store.ResolveThread(1, "sam", &ctx.Thread.Revision)
	require.NoError(t, err)
	_, err = store.PostMessage(entity.Message{TaskID: 1, Author: "lee", Body: "One more thing"})
	require.NoError(t, err)
	thread, err := store.Thread(1, repository.MessageFilter{}, true)
	require.NoError(t, err)
	require.Len(t, thread.StatusHistory, 3)
	require.Equal(t, uint64(9), thread.StatusHistory[0].MessageID)
	require.Equal(t, uint64(10), thread.StatusHistory[2].MessageID)
}
