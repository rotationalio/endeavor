package bolt

import (
	"github.com/rotationalio/endeavor/pkg/store/dsn"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/kv/namespace"
	bolt "go.etcd.io/bbolt"
)

// Store implements the kv.Store interface using a BoltDB backend.
type Store struct {
	db *bolt.DB
}

func Open(uri *dsn.DSN) (_ *Store, err error) {
	// Ensure that only bolt scheme is used.
	if uri.Scheme != dsn.Bolt {
		return nil, errors.ErrUnknownScheme
	}

	// Require a path in order to open the database connection (no in-memory databases).
	if uri.Path == "" {
		return nil, errors.ErrPathRequired
	}

	// Open the Bolt database in read/write mode
	s := &Store{}
	if s.db, err = bolt.Open(uri.Path, 0600, nil); err != nil {
		return nil, err
	}

	// Initialize the collections
	if err = s.Initialize(); err != nil {
		return nil, err
	}

	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

// Initialize ensures that the Bolt database has the necessary namespaces
// required by the application.
func (s *Store) Initialize() (err error) {
	// Create namespaces in a single transaction
	return s.db.Update(func(tx *bolt.Tx) error {
		for name := range namespace.AllNamespaces {
			if _, err := tx.CreateBucketIfNotExists([]byte(name)); err != nil {
				return err
			}
		}
		return nil
	})
}
