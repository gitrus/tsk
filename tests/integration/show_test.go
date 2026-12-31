package integration_test

import (
	"encoding/json"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/repository"
)

func (c *cliFixture) revision(args ...string) int {
	c.t.Helper()
	var result struct {
		Revision int `json:"revision"`
	}
	require.NoError(c.t, json.Unmarshal([]byte(c.run(append(args, "--json")...)), &result))
	require.Positive(c.t, result.Revision)
	return result.Revision
}

func TestShowTask(t *testing.T) {
	c := newCLI(t)
	c.run("mod", "1", "-p", "high", "-d", "1h")
	c.run("note", "1", "second note")
	c.run("msg", "1", "Private discussion text")
	c.run("field", "set", "1", "schema", "--ref", "export.yaml")

	var rows []map[string]any
	var shown map[string]any
	require.NoError(t, json.Unmarshal([]byte(c.run("ls", "-f", "json")), &rows))
	raw := c.run("show", "1", "--json")
	require.JSONEq(t, raw, c.run("show", "1", "-f", "json"))
	require.NoError(t, json.Unmarshal([]byte(raw), &shown))
	for key, value := range rows[0] {
		require.Equal(t, value, shown[key], key)
	}
	require.Equal(t, float64(1), shown["message_count"])
	for _, out := range []string{raw, c.run("show", "1")} {
		for _, want := range []string{"Export CSV", "high", "original note", "second note", "export.yaml", "open"} {
			require.Contains(t, out, want)
		}
		require.NotContains(t, out, "Private discussion text")
	}
	c.reject("show", "999")
}

func TestStaleDiscussionCannotPublishField(t *testing.T) {
	c := newCLI(t)
	c.run("msg", "1", "Use v2?")
	c.run("msg", "1", "Yes", "--as", "lee")
	before := c.revision("show", "1")
	c.run("msg", "1", "Stop, v2 breaks existing clients", "--as", "lee")
	current := c.revision("show", "1")
	require.Greater(t, current, before)

	for _, args := range [][]string{
		{"field", "set", "1", "contract", "v2", "--ref", "msg:2"},
		{"thread", "resolve", "1"},
		{"mod", "1", "-s", "done"},
	} {
		out, err := c.execute(append(args, "--expect", strconv.Itoa(before), "--json")...)
		var conflict *repository.TaskConflict
		require.ErrorAs(t, err, &conflict)
		require.JSONEq(t, `{"error":"revision_conflict","current":{"id":1,"revision":`+strconv.Itoa(current)+`}}`, out)
	}
	require.Equal(t, current, c.revision("show", "1"))
	require.JSONEq(t, "[]", c.run("field", "history", "1", "--json"))
	require.Contains(t, c.run("show", "1"), "todo")
	require.Contains(t, c.run("thread", "1"), "open")
}

func TestTaskRevisionScope(t *testing.T) {
	c := newCLI(t)
	before := c.revision("show", "1")
	c.run("msg", "2", "Independent discussion")
	c.run("done", "2")
	require.Equal(t, before, c.revision("show", "1"))
	updated := c.revision("mod", "1", "-p", "high", "--expect", strconv.Itoa(before))
	require.Greater(t, updated, before)
	require.Equal(t, updated, c.revision("show", "1"))

	for _, args := range [][]string{{"todo", "1"}, {"doing", "1"}, {"done", "1"}, {"note", "1", "check"}, {"msg", "1", "ready?"}} {
		c.run(args...)
		next := c.revision("show", "1")
		require.Greater(t, next, updated)
		updated = next
	}
	field := c.revision("field", "set", "1", "room", "B", "--expect", strconv.Itoa(updated))
	require.Equal(t, field, c.revision("show", "1"))
	c.reject("thread", "resolve", "1", "--expect", strconv.Itoa(updated))
	resolved := c.revision("thread", "resolve", "1", "--expect", strconv.Itoa(field))
	require.Greater(t, resolved, field)
	require.Equal(t, resolved, c.revision("show", "1"))
	require.Contains(t, c.run("show", "1"), "done")
	require.Contains(t, c.run("thread", "1"), "resolved")
}

func TestFieldRemovalKeepsHistory(t *testing.T) {
	c := newCLI(t)
	first := c.revision("field", "set", "1", "room", "A")
	second := c.revision("field", "set", "1", "room", "B")
	c.reject("field", "rm", "1", "room", "--expect", strconv.Itoa(first))
	require.Contains(t, c.run("field", "ls", "1"), "B")
	removed := c.revision("field", "rm", "1", "room", "--as", "lee", "--expect", strconv.Itoa(second))
	require.Greater(t, removed, second)
	require.JSONEq(t, "[]", c.run("field", "ls", "1", "--json"))
	require.NotContains(t, c.run("show", "1"), "room")
	c.reject("field", "rm", "1", "room")
	c.reject("field", "set", "1", "room", "C", "--expect", "-1")
	require.Equal(t, removed, c.revision("show", "1"))
	c.run("field", "set", "1", "room", "C", "--expect", strconv.Itoa(removed))
	var history []entity.Knowledge
	require.NoError(t, json.Unmarshal([]byte(c.run("field", "history", "1", "room", "--json")), &history))
	require.Len(t, history, 4)
	require.Equal(t, "local", history[0].Author)
	require.True(t, history[2].Removed)
	require.Equal(t, "lee", history[2].Author)
	require.Equal(t, "C", history[3].Value)
}
