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
	t.Setenv("TSK_ACTOR", "")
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

func TestJSONOutputOptions(t *testing.T) {
	cli := newCLI(t)
	cli.run("msg", "1", "@local hello")
	for _, args := range [][]string{{"ls"}, {"thread", "1"}, {"inbox"}, {"context", "1"}, {"know", "history", "1"}} {
		long := cli.run(append(args, "--json")...)
		require.JSONEq(t, long, cli.run(append(args, "-f", "json")...))
	}
	require.JSONEq(t, "[]", cli.run("ls", "-s", "done", "--json"))
	cli.reject("ls", "--json", "-f", "table")
	cli.reject("msg", "1", "conflict", "--json", "-f", "text")
}
