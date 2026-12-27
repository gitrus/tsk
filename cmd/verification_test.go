package cmd

import (
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kakengloh/tsk/entity"
)

func TestVerifiedCompletion(t *testing.T) {
	store := discussionStore(t)
	run := func(args ...string) string { t.Helper(); return teamCLI(t, store, false, args...) }
	reject := func(args ...string) string { t.Helper(); return teamCLI(t, store, true, args...) }
	state := func(want string) {
		t.Helper()
		var snapshot entity.TaskContext
		require.NoError(t, json.Unmarshal([]byte(run("context", "1", "--json")), &snapshot))
		require.NotNil(t, snapshot.Verification)
		require.Equal(t, want, snapshot.Verification.State)
	}
	a, b, web, suite := strings.Repeat("a", 40), strings.Repeat("b", 40), strings.Repeat("c", 40), strings.Repeat("d", 64)
	report := func(result, api string) []string {
		return []string{"verify", "1", result, "--tested", "api=" + api + ",web=" + web, "--suite", suite, "--report", "reports/81.json", "--as", "tests"}
	}
	reject("share", "1", "--repos", "api", "--tester", "tests")
	t.Setenv("TSK_AGENT_ID", "api")
	reject("share", "1", "--repos", "api,web", "--tester", "web")
	reject("share", "1", "--repos", "web", "--tester", "tests")
	run("share", "1", "--repos", "api,web", "--tester", "tests")
	reject("share", "1", "--repos", "api", "--tester", "tests")
	reject("done", "1")
	reject("mod", "1", "--status", "done")
	reject("done", "1", "--verified")
	reject("submit", "1", "deadbeef")
	reject("submit", "1", a, "--as", "tests")
	run("submit", "1", a)
	reject(report("pass", a)...)
	run("submit", "1", web, "--as", "web")
	state("pending")
	reject("verify", "1", "pass", "--tested", "api="+a, "--suite", suite, "--report", "x", "--as", "tests")
	reject("verify", "1", "pass", "--tested", "api="+a+",web="+web, "--suite", suite, "--report", "x")
	run(report("fail", a)...)
	state("fail")
	reject("done", "1", "--verified")
	run(report("pass", a)...)
	state("pass")
	reject("submit", "1", b)
	run("submit", "1", b, "--expect", a)
	state("stale")
	require.Contains(t, reject("done", "1", "--verified"), "api")
	reject(report("pass", a)...)
	run("submit", "1", a, "--expect", b)
	// Reverting the SHA must not silently restore an older pass.
	state("stale")
	reject("done", "1", "--verified")
	run(report("pass", a)...)
	reject("done", "1", "--verified", "--as", "astra")
	reject("done", "1")
	run("done", "1", "--verified")
	task, err := store.GetTaskByID(1)
	require.NoError(t, err)
	require.Equal(t, entity.TaskStatusDone, task.Status)
	reject("submit", "1", b, "--expect", a)
	reject(report("fail", a)...)
	var history []entity.Evidence
	require.NoError(t, json.Unmarshal([]byte(run("evidence", "1", "--json")), &history))
	require.Len(t, history, 3)
	require.Equal(t, "fail", history[0].Result)
	require.Equal(t, web, history[0].Tested["web"])
	run("mod", "1", "-s", "doing")
	state("stale")
	reject("done", "1", "--verified")
	require.NoError(t, store.DeleteTask(1))
	reject("evidence", "1")

	// No explicit actor or test results needed for ordinary tasks.
	t.Setenv("TSK_AGENT_ID", "")
	run("done", "2")
	personal, err := store.GetTaskByID(2)
	require.NoError(t, err)
	require.Equal(t, entity.TaskStatusDone, personal.Status)
}

func TestSubmissionRacingClosure(t *testing.T) {
	store := discussionStore(t)
	a, b := strings.Repeat("a", 40), strings.Repeat("b", 40)
	_, err := store.Share(1, entity.Team{Coordinator: "api", Tester: "tests", Repos: map[string]string{"api": ""}})
	require.NoError(t, err)
	_, err = store.Submit(1, "api", a, "")
	require.NoError(t, err)
	_, err = store.Verify(1, entity.Evidence{Tester: "tests", Tested: map[string]string{"api": a}, Result: "pass", Suite: b, Report: "run-1"})
	require.NoError(t, err)
	var submitErr, closeErr error
	var wg sync.WaitGroup
	wg.Go(func() { _, submitErr = store.Submit(1, "api", b, a) })
	wg.Go(func() { _, closeErr = store.CompleteVerified(1, "api") })
	wg.Wait()
	ctx, err := store.Context(1)
	require.NoError(t, err)
	if closeErr == nil {
		require.Error(t, submitErr)
		require.Equal(t, "done", ctx.Status)
		require.Equal(t, a, ctx.Verification.Repos["api"])
	} else {
		require.NoError(t, submitErr)
		require.NotEqual(t, "done", ctx.Status)
		require.Equal(t, "stale", ctx.Verification.State)
		require.Equal(t, b, ctx.Verification.Repos["api"])
	}
}
