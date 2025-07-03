package sqlite_test

import (
	"context"
	"database/sql"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/rotationalio/endeavor/pkg/store/dsn"
	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	db "github.com/rotationalio/endeavor/pkg/store/sql/sqlite"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
	"go.rtnl.ai/ulid"
)

type storeTestSuite struct {
	suite.Suite
	dbpath string
	store  *db.Store
}

func (s *storeTestSuite) SetupSuite() {
	s.CreateDB()
}

func (s *storeTestSuite) CreateDB() {
	var err error

	require := s.Require()

	if s.dbpath == "" {
		s.dbpath = filepath.Join(s.T().TempDir(), "test.db")
	}

	uri, _ := dsn.Parse("sqlite3:///" + s.dbpath)
	s.store, err = db.Open(uri)
	require.NoError(err, "failed to open sqlite3 database")

	// Execute SQL fixtures
	paths, err := filepath.Glob("testdata/*.sql")
	require.NoError(err, "failed to find SQL fixtures")

	tx, err := s.store.BeginTx(context.Background(), nil)
	require.NoError(err, "failed to begin transaction")
	defer tx.Rollback()

	for _, path := range paths {
		sql, err := os.ReadFile(path)
		require.NoError(err, "failed to read SQL fixture")

		_, err = tx.Exec(string(sql))
		require.NoError(err, "failed to execute SQL fixture: %s", path)
	}

	require.NoError(tx.Commit(), "failed to commit transaction")
}

func (s *storeTestSuite) ResetDB() {
	require := s.Require()
	require.NoError(s.store.Close(), "failed to close database connection")
	require.NoError(os.Remove(s.dbpath), "failed to delete the database file")
	s.CreateDB()
}

func TestStore(t *testing.T) {
	suite.Run(t, new(storeTestSuite))
}

func TestConnectClose(t *testing.T) {
	t.Run("ReadWrite", func(t *testing.T) {
		uri, _ := dsn.Parse("sqlite3:///" + filepath.Join(t.TempDir(), "test.db"))

		store, err := db.Open(uri)
		require.NoError(t, err, "could not open connection to temporary sqlite database")

		tx, err := store.BeginTx(context.Background(), nil)
		require.NoError(t, err, "could not create write transaction")
		tx.Rollback()

		tx, err = store.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true})
		require.NoError(t, err, "could not create readonly transaction")
		tx.Rollback()

		err = store.Close()
		require.NoError(t, err, "should be able to close the db without error when not connected")
	})

	t.Run("ReadOnly", func(t *testing.T) {
		uri, _ := dsn.Parse("sqlite3:///" + filepath.Join(t.TempDir(), "test.db") + "?readonly=true")

		store, err := db.Open(uri)
		require.NoError(t, err, "could not open connection to temporary sqlite database")

		tx, err := store.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: false})
		require.ErrorIs(t, err, dberr.ErrReadOnly, "created write transaction in readonly mode")
		require.Nil(t, tx, "expected no transaction to be returned")

		tx, err = store.BeginTx(context.Background(), &sql.TxOptions{ReadOnly: true})
		require.NoError(t, err, "could not create readonly transaction")
		tx.Rollback()

		err = store.Close()
		require.NoError(t, err, "should be able to close the db without error when not connected")
	})

	t.Run("Failures", func(t *testing.T) {
		tests := []struct {
			uri *dsn.DSN
			err error
		}{
			{
				&dsn.DSN{Scheme: "leveldb"},
				dberr.ErrUnknownScheme,
			},
			{
				&dsn.DSN{Scheme: "sqlite3"},
				dberr.ErrPathRequired,
			},
		}

		for i, tc := range tests {
			_, err := db.Open(tc.uri)
			require.ErrorIs(t, err, tc.err, "test case %d failed", i)
		}
	})
}

// Database IDs in the fixtures are hex encoded ULIDs. This function allows tests to
// reference them by their hex string representation to make writing tests easier.
func mustParseHexULID(hexULID string) (id ulid.ULID) {
	bytes, err := hex.DecodeString(hexULID)
	if err != nil {
		panic(err)
	}
	return ulid.MustParse(bytes)
}
