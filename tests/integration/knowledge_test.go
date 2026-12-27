package integration_test

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kakengloh/tsk/entity"
)

func TestKnowledgeHandoff(t *testing.T) {
	cli := newCLI(t)
	run := cli.run
	cli.reject("know", "set", "1", "contract", "v1")
	t.Setenv("TSK_AGENT_ID", "api")
	var first entity.Knowledge
	require.NoError(t, json.Unmarshal([]byte(run("know", "set", "1", "contract", "v1", "--json")), &first))
	require.Equal(t, "api", first.Author)
	require.Positive(t, first.Revision)
	conflict := cli.reject("know", "set", "1", "contract", "v2", "--json")
	require.True(t, json.Valid([]byte(conflict)), conflict)
	require.Contains(t, conflict, "revision_conflict")
	require.Contains(t, conflict, "v1")
	run("msg", "1", "Use v2?", "--kind", "question")
	run("msg", "1", "Yes", "--reply-to", "1", "--as", "astra")
	run("know", "set", "1", "contract", "v2", "--expect", strconv.Itoa(first.Revision), "--ref", "msg:2")
	run("know", "set", "1", "schema", "--ref", "api.yaml")
	run("know", "set", "2", "contract", "private to other task")
	run("mod", "1", "-s", "doing")
	var ctx entity.TaskContext
	read := func() {
		t.Helper()
		require.NoError(t, json.Unmarshal([]byte(run("context", "1", "--json")), &ctx))
	}
	read()
	require.Equal(t, "doing", ctx.Status)
	require.Len(t, ctx.OpenQuestions, 1)
	require.Len(t, ctx.Knowledge, 2)
	require.Equal(t, "v2", ctx.Knowledge[0].Value)
	require.Equal(t, "api.yaml", ctx.Knowledge[1].Ref)
	before := ctx.NextRevision
	run("thread", "1")
	read()
	require.Equal(t, before, ctx.NextRevision)
	cli.reject("resolve", "2")
	run("resolve", "1", "--as", "tests", "--ref", "msg:2")
	read()
	require.Empty(t, ctx.OpenQuestions)
	require.Greater(t, ctx.NextRevision, before)
	require.Contains(t, run("thread", "1"), "resolved by tests")
	cli.reject("resolve", "1")
	var history []entity.Knowledge
	require.NoError(t, json.Unmarshal([]byte(run("know", "ls", "1", "--key", "contract", "--history", "-f", "json")), &history))
	require.Equal(t, []entity.Knowledge{first, ctx.Knowledge[0]}, history)
	run("rm", "1")
	cli.reject("resolve", "1")
	cli.reject("context", "1")
	require.Contains(t, run("context", "2"), "private to other task")
}

func TestLongKnowledgeCanBeFetched(t *testing.T) {
	cli := newCLI(t)
	text := strings.Repeat("x", 513)
	cli.run("know", "set", "1", "design", text, "--as", "human")
	out := cli.run("context", "1")
	require.Contains(t, out, "513 bytes omitted")
	require.Contains(t, out, "tsk know ls 1 --key design")
	require.Contains(t, cli.run("know", "ls", "1", "--key", "design"), text)
}
