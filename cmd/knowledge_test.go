package cmd

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/repository"
)

func teamCLI(t *testing.T, store taskStore, wantErr bool, args ...string) string {
	t.Helper()
	root := NewRootCommand()
	root.AddCommand(newKnowCommand(store), newResolveCommand(store), newContextCommand(store), newMessageCommand(store), newThreadCommand(store), NewModCommand(store), newTeamDoneCommand(store), newShareCommand(store), newSubmitCommand(store), newVerifyCommand(store), newEvidenceCommand(store))
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	if wantErr {
		require.Error(t, err, "%q", args)
	} else {
		require.NoError(t, err, "%q", args)
	}
	return out.String()
}

func TestKnowledgeHandoff(t *testing.T) {
	store := discussionStore(t)
	run := func(args ...string) string { t.Helper(); return teamCLI(t, store, false, args...) }
	teamCLI(t, store, true, "know", "set", "1", "contract", "v1")
	t.Setenv("TSK_AGENT_ID", "api")
	var first entity.Knowledge
	require.NoError(t, json.Unmarshal([]byte(run("know", "set", "1", "contract", "v1", "--json")), &first))
	require.Equal(t, "api", first.Author)
	require.Positive(t, first.Revision)
	conflict := teamCLI(t, store, true, "know", "set", "1", "contract", "v2", "--json")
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
	teamCLI(t, store, true, "resolve", "2")
	run("resolve", "1", "--as", "tests", "--ref", "msg:2")
	read()
	require.Empty(t, ctx.OpenQuestions)
	require.Greater(t, ctx.NextRevision, before)
	require.Contains(t, run("thread", "1"), "resolved by tests")
	teamCLI(t, store, true, "resolve", "1")
	var history []entity.Knowledge
	require.NoError(t, json.Unmarshal([]byte(run("know", "ls", "1", "--key", "contract", "--history", "-f", "json")), &history))
	require.Equal(t, []entity.Knowledge{first, ctx.Knowledge[0]}, history)
	require.NoError(t, store.DeleteTask(1))
	teamCLI(t, store, true, "resolve", "1")
	teamCLI(t, store, true, "context", "1")
	require.Contains(t, run("context", "2"), "private to other task")
}

func TestLongKnowledgeCanBeFetched(t *testing.T) {
	s := discussionStore(t)
	text := strings.Repeat("x", 513)
	teamCLI(t, s, false, "know", "set", "1", "design", text, "--as", "human")
	out := teamCLI(t, s, false, "context", "1")
	require.Contains(t, out, "513 bytes omitted")
	require.Contains(t, out, "tsk know ls 1 --key design")
	require.Contains(t, teamCLI(t, s, false, "know", "ls", "1", "--key", "design"), text)
}

func TestSnapshotDuringContendedWrites(t *testing.T) {
	s := discussionStore(t)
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
