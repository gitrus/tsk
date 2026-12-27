package repository

import "go.etcd.io/bbolt"

// Each CLI process opens the same file. Avoid committing empty write
// transactions while other processes are waiting for the database lock.
func bucketReady(db *bbolt.DB, name, requiredKey string) (bool, error) {
	var ready bool
	err := db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(name))
		ready = b != nil && (requiredKey == "" || b.Get([]byte(requiredKey)) != nil)
		return nil
	})
	return ready, err
}
