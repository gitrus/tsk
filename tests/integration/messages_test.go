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
	require.JSONEq(t, `{"task_id":1,"revision":0,"messages":[]}`, run("thread", "1", "-f", "json"))
	t.Setenv("TSK_ACTOR", "api")
	var q entity.Message
	require.NoError(t, json.Unmarshal([]byte(run("msg", "1", "@astra @opus Delimiter?", "--label", "question", "-f", "json")), &q))
	require.Equal(t, "api", q.Author)
	require.Equal(t, uint64(1), q.ID)
	require.Equal(t, []string{"astra", "opus"}, q.Mentions)
	require.False(t, q.CreatedAt.IsZero())
	require.Contains(t, run("inbox", "--as", "opus"), "Delimiter?")
	require.JSONEq(t, "[]", run("inbox", "--as", "tests", "-f", "json"))
	run("msg", "2", "Other task @astra")
	run("msg", "1", "@api Use comma", "--as", "astra", "--label", "finding")
	run("msg", "1", "Comma confirmed @tests, @astra", "--label", "decision")
	require.Contains(t, run("inbox"), "@api Use comma")
	require.Contains(t, run("inbox", "--as", "tests"), "Comma confirmed")
	require.NotContains(t, run("thread", "1"), "Other task")
	require.NotContains(t, run("thread", "1", "--label", "decision"), "Delimiter?")
	require.Contains(t, run("thread", "1", "--label", "decision"), "Comma confirmed")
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
	out, err := cli.execute("msg", "1", "Try tabs", "--label", "idea")
	require.NoError(t, err)
	require.Contains(t, out, "local  [idea]")
	for _, args := range [][]string{
		{"2", "   "}, {"2", "message", "--format", "bad"}, {"2", "message", "--label", "bad label"},
		{"2", "message", "--as", "a b"}, {"2", "message", "--to", "sam"}, {"2", "message", "--as", "sam."},
		{"2", "message", "--reply-to", "1"},
		{"2", "\x1b[2J"}, {"0", "text"}, {"999", "text"},
	} {
		_, err := cli.execute(append([]string{"msg"}, args...)...)
		require.Error(t, err, "%v", args)
	}
	out, err = cli.execute("thread", "2", "-f", "json")
	require.NoError(t, err)
	require.JSONEq(t, `{"task_id":2,"revision":0,"messages":[]}`, out)
	_, err = cli.execute("thread", "999")
	require.ErrorIs(t, err, repository.ErrTaskNotFound)
}

func TestOptionalMessageLabels(t *testing.T) {
	cli := newCLI(t)
	run := cli.run
	plain := run("msg", "1", "Doors open at nine", "--json")
	require.Contains(t, plain, `"author":"local"`)
	require.NotContains(t, plain, `"label"`)
	require.NotContains(t, plain, `"kind"`)
	require.NotContains(t, run("thread", "1"), "[]")
	t.Setenv("TSK_ACTOR", "lee")
	posted := run("msg", "1", "@lee Room costs $60", "--as", "sam", "--label", "budget", "--json")
	require.Contains(t, posted, `"author":"sam"`)
	require.Contains(t, posted, `"label":"budget"`)
	require.JSONEq(t, `{"task_id":1,"status":"open","revision":2,"messages":[`+posted+"]}", run("thread", "1", "--label", "budget", "--json"))
	require.JSONEq(t, "["+posted+"]", run("inbox", "--label", "budget", "-f", "json"))
	require.JSONEq(t, "[]", run("inbox", "--as", "sam", "--json"))
	require.NotContains(t, run("context", "1", "--json"), "Room costs")
	cli.reject("thread", "1", "--label", "bad label")
	cli.reject("msg", "1", "no label", "--label", "")
}

func TestThreadLifecycle(t *testing.T) {
	cli := newCLI(t)
	run := cli.run
	t.Setenv("TSK_ACTOR", "sam")
	cli.reject("resolve", "1")
	cli.reject("resolve", "999")
	require.JSONEq(t, `{"task_id":1,"messages":[],"revision":0,"status_history":[]}`, run("thread", "1", "--history", "--json"))
	run("msg", "2", "Other task")
	run("msg", "1", "@lee Room A?")
	run("msg", "1", "Room B", "--as", "lee")
	require.NotContains(t, run("thread", "1", "--json"), "status_history")
	require.JSONEq(t, `{"error":"revision_conflict","current":{"status":"open","revision":2}}`, cli.reject("resolve", "1", "--expect", "1", "--json"))
	cli.reject("resolve", "1", "--expect", "0")
	require.JSONEq(t, `{"status":"resolved","revision":3}`, run("resolve", "1", "--expect", "2", "--json"))
	cli.reject("resolve", "1")
	run("done", "1")
	require.Contains(t, run("context", "1"), "resolved")
	run("msg", "1", "@sam Follow up", "--as", "lee")
	var thread entity.Thread
	require.NoError(t, json.Unmarshal([]byte(run("thread", "1", "--after", "4", "--label", "other", "--history", "--json")), &thread))
	require.Empty(t, thread.Messages)
	require.Equal(t, entity.ThreadState{Status: "open", Revision: 4}, thread.ThreadState)
	require.Len(t, thread.StatusHistory, 3)
	for i, want := range []struct {
		status, actor string
		id            uint64
	}{{"open", "sam", 2}, {"resolved", "sam", 0}, {"open", "lee", 4}} {
		change := thread.StatusHistory[i]
		require.Equal(t, want.status, change.Status)
		require.Equal(t, want.actor, change.Actor)
		require.Equal(t, want.id, change.MessageID)
		require.False(t, change.At.IsZero())
	}
	var ctx entity.TaskContext
	out := run("context", "1", "--json")
	require.NotContains(t, out, "status_history")
	require.NotContains(t, out, "Follow up")
	require.NoError(t, json.Unmarshal([]byte(out), &ctx))
	require.Equal(t, "done", ctx.Status)
	require.Equal(t, thread.ThreadState, ctx.Thread)
	run("resolve", "1")
	require.Contains(t, run("thread", "2"), "open")
	run("rm", "1")
	cli.reject("thread", "1", "--history")
	require.JSONEq(t, "[]", run("inbox", "--json"))
}

func TestMentionRouting(t *testing.T) {
	cli := newCLI(t)
	body := "Please ask (@sam), @lee.v2 and @sam. Skip dev@company.com and `@code`. #31"
	out := cli.run("msg", "1", body, "--json")
	var message entity.Message
	require.NoError(t, json.Unmarshal([]byte(out), &message))
	require.Equal(t, body, message.Body)
	require.Equal(t, []string{"sam", "lee.v2"}, message.Mentions)
	require.NotContains(t, out, `"to"`)
	require.NotContains(t, out, `"reply_to"`)
	for _, actor := range []string{"sam", "lee.v2"} {
		require.JSONEq(t, "["+out+"]", cli.run("inbox", "--as", actor, "--json"))
	}
	for _, actor := range []string{"Sam", "company.com", "code", "lee"} {
		require.JSONEq(t, "[]", cli.run("inbox", "--as", actor, "--json"))
	}
}
