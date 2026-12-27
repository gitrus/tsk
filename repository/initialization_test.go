package repository_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.etcd.io/bbolt"

	"github.com/kakengloh/tsk/entity"
	"github.com/kakengloh/tsk/repository"
)

func TestOpeningInitializedStoreDoesNotWrite(t *testing.T) {
	db, err := bbolt.Open(filepath.Join(t.TempDir(), "test.db"), 0600, nil)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	config, err := repository.NewBoltConfigRepository(db)
	require.NoError(t, err)
	_, err = repository.NewBoltTaskRepository(db)
	require.NoError(t, err)
	custom := entity.ReminderConfig{Time: []time.Duration{time.Minute}}
	require.NoError(t, config.SetReminder(custom))
	txID := func() int {
		var id int
		require.NoError(t, db.View(func(tx *bbolt.Tx) error { id = tx.ID(); return nil }))
		return id
	}
	before := txID()
	config, err = repository.NewBoltConfigRepository(db)
	require.NoError(t, err)
	_, err = repository.NewBoltTaskRepository(db)
	require.NoError(t, err)
	require.Equal(t, before, txID())
	got, err := config.GetReminder()
	require.NoError(t, err)
	require.Equal(t, custom, got)
}
