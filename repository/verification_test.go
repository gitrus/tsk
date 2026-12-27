package repository_test

import (
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kakengloh/tsk/entity"
)

func TestSubmissionRacingClosure(t *testing.T) {
	store := taskStore(t)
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
