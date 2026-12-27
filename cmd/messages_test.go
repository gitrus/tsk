package cmd

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.etcd.io/bbolt"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/repository"
)

func discussionStore(t *testing.T) *repository.BoltTaskRepository {
	t.Helper()
	t.Setenv("TSK_AGENT_ID", "")
	db, err := bbolt.Open(filepath.Join(t.TempDir(), "test.db"), 0600, nil)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	store, err := repository.NewBoltTaskRepository(db)
	require.NoError(t, err)
	for _, title := range []string{"Export CSV", "Import CSV"} {
		_, err = store.CreateTask(title, entity.TaskPriorityLow, entity.TaskStatusTodo, time.Time{}, "original note")
		require.NoError(t, err)
	}
	return store
}

func executeDiscussion(store repository.MessageRepository, args ...string) (string, error) {
	c := NewRootCommand()
	c.AddCommand(newMessageCommand(store), newThreadCommand(store), newInboxCommand(store))
	var out bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&out)
	c.SetArgs(args)
	err := c.Execute()
	return out.String(), err
}

func TestSharedTaskConversation(t *testing.T) {
	store := discussionStore(t)
	run := func(args ...string) string {
		t.Helper()
		out, err := executeDiscussion(store, args...)
		require.NoError(t, err)
		return out
	}
	require.JSONEq(t, "[]", run("thread", "1", "-f", "json"))
	t.Setenv("TSK_AGENT_ID", "api")
	var q entity.Message
	require.NoError(t, json.Unmarshal([]byte(run("msg", "1", "Delimiter?", "--kind", "question", "--to", "astra,opus", "-f", "json")), &q))
	require.Equal(t, "api", q.Author)
	require.Equal(t, uint64(1), q.ID)
	require.Equal(t, []string{"astra", "opus"}, q.To)
	require.False(t, q.CreatedAt.IsZero())
	require.Contains(t, run("inbox", "--as", "opus"), "Delimiter?")
	require.JSONEq(t, "[]", run("inbox", "--as", "tests", "-f", "json"))
	run("msg", "2", "Other task", "--to", "astra")
	run("msg", "1", "Use comma", "--as", "astra", "--reply-to", "1", "--kind", "finding")
	run("msg", "1", "Comma confirmed", "--kind", "decision", "--to", "tests,astra")
	require.Contains(t, run("inbox"), "astra -> api (reply to #1)")
	require.Contains(t, run("inbox", "--as", "tests"), "Comma confirmed")
	require.NotContains(t, run("thread", "1"), "Other task")
	require.NotContains(t, run("thread", "1", "--kind", "decision"), "Delimiter?")
	require.Contains(t, run("thread", "1", "--kind", "decision"), "Comma confirmed")
	inbox := run("inbox", "--as", "astra", "--after", "1", "-f", "json")
	require.Equal(t, inbox, run("inbox", "--as", "astra", "--after", "1", "-f", "json"))
	var entries []entity.Message
	require.NoError(t, json.Unmarshal([]byte(inbox), &entries))
	require.Len(t, entries, 2)
	require.Equal(t, uint64(2), entries[0].ID)
	require.Equal(t, uint64(4), entries[1].ID)
	require.NoError(t, store.DeleteTask(1))
	require.NotContains(t, run("inbox", "--as", "astra"), "Delimiter?")
	require.Contains(t, run("inbox", "--as", "astra"), "Other task")
}

func TestRejectedMessagesDoNotAppend(t *testing.T) {
	store := discussionStore(t)
	out, err := executeDiscussion(store, "msg", "1", "Try tabs", "--kind", "idea")
	require.NoError(t, err)
	require.Contains(t, out, "human  [idea]")
	for _, args := range [][]string{
		{"2", "   "}, {"2", "message", "--format", "bad"}, {"2", "message", "--kind", "bad"},
		{"2", "message", "--as", "a b"}, {"2", "message", "--to", "a,,b"},
		{"2", "message", "--reply-to", "1"}, {"2", "message", "--reply-to", "0"},
		{"2", "message", "--reply-to", "999"}, {"2", "\x1b[2J"}, {"0", "text"}, {"999", "text"},
	} {
		_, err := executeDiscussion(store, append([]string{"msg"}, args...)...)
		require.Error(t, err, "%v", args)
	}
	out, err = executeDiscussion(store, "thread", "2", "-f", "json")
	require.NoError(t, err)
	require.JSONEq(t, "[]", out)
	_, err = executeDiscussion(store, "thread", "999")
	require.ErrorIs(t, err, repository.ErrTaskNotFound)
}
