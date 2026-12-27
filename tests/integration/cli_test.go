package integration_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"go.etcd.io/bbolt"

	"github.com/kakengloh/tsk/cmd"
	"github.com/kakengloh/tsk/repository"
)

type cliFixture struct {
	t      *testing.T
	config *repository.BoltConfigRepository
	tasks  *repository.BoltTaskRepository
}

func newCLI(t *testing.T) *cliFixture {
	t.Helper()
	t.Setenv("TSK_AGENT_ID", "")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	db, err := bbolt.Open(filepath.Join(t.TempDir(), "test.db"), 0600, nil)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	config, err := repository.NewBoltConfigRepository(db)
	require.NoError(t, err)
	tasks, err := repository.NewBoltTaskRepository(db)
	require.NoError(t, err)
	cli := &cliFixture{t: t, config: config, tasks: tasks}
	cli.run("new", "Export CSV", "--note", "original note")
	cli.run("new", "Import CSV", "--note", "original note")
	return cli
}

func (c *cliFixture) execute(args ...string) (string, error) {
	root := cmd.NewCommand(c.config, c.tasks)
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&out)
	root.SetArgs(args)
	err := root.Execute()
	return out.String(), err
}

func (c *cliFixture) run(args ...string) string {
	c.t.Helper()
	out, err := c.execute(args...)
	require.NoError(c.t, err, "%q", args)
	return out
}

func (c *cliFixture) reject(args ...string) string {
	c.t.Helper()
	out, err := c.execute(args...)
	require.Error(c.t, err, "%q", args)
	return out
}
