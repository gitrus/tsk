package integration_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/repository"
)

func TestSharedTaskConversation(t *testing.T) {
	cli := newCLI(t)
	run := cli.run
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
	run("rm", "1")
	require.NotContains(t, run("inbox", "--as", "astra"), "Delimiter?")
	require.Contains(t, run("inbox", "--as", "astra"), "Other task")
}

func TestRejectedMessagesDoNotAppend(t *testing.T) {
	cli := newCLI(t)
	out, err := cli.execute("msg", "1", "Try tabs", "--kind", "idea")
	require.NoError(t, err)
	require.Contains(t, out, "human  [idea]")
	for _, args := range [][]string{
		{"2", "   "}, {"2", "message", "--format", "bad"}, {"2", "message", "--kind", "bad"},
		{"2", "message", "--as", "a b"}, {"2", "message", "--to", "a,,b"},
		{"2", "message", "--reply-to", "1"}, {"2", "message", "--reply-to", "0"},
		{"2", "message", "--reply-to", "999"}, {"2", "\x1b[2J"}, {"0", "text"}, {"999", "text"},
	} {
		_, err := cli.execute(append([]string{"msg"}, args...)...)
		require.Error(t, err, "%v", args)
	}
	out, err = cli.execute("thread", "2", "-f", "json")
	require.NoError(t, err)
	require.JSONEq(t, "[]", out)
	_, err = cli.execute("thread", "999")
	require.ErrorIs(t, err, repository.ErrTaskNotFound)
}
