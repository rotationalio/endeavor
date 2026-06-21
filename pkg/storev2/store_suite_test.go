package store_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	store "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/postgres"
	"go.rtnl.ai/endeavor/pkg/storev2/sqlite"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/tidal/suite/fixtures"
	"go.rtnl.ai/x/dsn"
)

//=============================================================================
// Store Test Suite
//=============================================================================

// storeSuite runs public store behavior tests against a migrated database.
type storeSuite struct {
	tsuite.DatabaseSuite
	Store *store.Store
}

// TestStoreSQLite runs store tests against SQLite.
func TestStoreSQLite(t *testing.T) {
	runStoreSuite(t, dsn.SQLite3, configureStoreSQLite)
}

// TestStorePostgres runs store tests against Postgres.
func TestStorePostgres(t *testing.T) {
	runStoreSuite(t, dsn.Postgres, configureStorePostgres)
}

// SetupSuite opens a production store against the suite database.
func (s *storeSuite) SetupSuite() {
	s.DatabaseSuite.SetupSuite()

	if s.DSN().Provider == dsn.SQLite3 {
		// Keep SQLite teardown and pragmas on one connection.
		s.DB.SetMaxOpenConns(1)
		s.DB.SetMaxIdleConns(1)
	}

	var err error
	dsnCopy := s.DSN()
	s.Store, err = store.Open((&dsnCopy).String())
	require.NoError(s.T(), err, "could not open store")
}

// TearDownSuite closes the production store before dropping the suite database.
func (s *storeSuite) TearDownSuite() {
	if s.Store != nil {
		require.NoError(s.T(), s.Store.Close())
		s.Store = nil
	}
	s.DatabaseSuite.TearDownSuite()
}

// SetupTest reloads shared reference rows after suite truncation.
func (s *storeSuite) SetupTest() {
	s.DatabaseSuite.SetupTest()
	s.applyBaseRefs()
}

// configureStoreSQLite prepares the suite for SQLite-backed store tests.
func configureStoreSQLite(t *testing.T, s *storeSuite, m tsuite.Migrations) {
	t.Helper()
	s.Provider = &tsuite.SQLiteProvider{}
	s.Migrations = m
	s.Teardown = tsuite.TeardownTruncate
}

// configureStorePostgres prepares the suite for Postgres-backed store tests.
func configureStorePostgres(t *testing.T, s *storeSuite, m tsuite.Migrations) {
	t.Helper()
	s.Provider = &tsuite.PostgresProvider{}
	s.Migrations = m
	s.Teardown = tsuite.TeardownTruncate

	_, err := s.ResolveDSN("")
	require.NoError(t, err, "postgres not configured (set POSTGRES_DATABASE_URL, TEST_DATABASE_URL, TIDAL_DATABASE_URL, DATABASE_URL, or PGHOST)")
}

// runStoreSuite loads migrations, configures the provider, and runs store suite tests.
func runStoreSuite(t *testing.T, provider string, configure func(*testing.T, *storeSuite, tsuite.Migrations)) {
	var (
		m   tsuite.Migrations
		err error
	)
	switch provider {
	case dsn.SQLite3:
		m, err = sqlite.LoadMigrations()
	case dsn.Postgres:
		m, err = postgres.LoadMigrations()
	default:
		t.Fatalf("unhandled provider %q", provider)
	}
	require.NoError(t, err)

	s := &storeSuite{}
	configure(t, s, m)
	tsuite.Run(t, s)
}

// applyBaseRefs loads deterministic FK rows shared with the model test suite.
func (s *storeSuite) applyBaseRefs() {
	_, file, _, ok := runtime.Caller(0)
	require.True(s.T(), ok, "could not resolve fixture path")

	providerDirPath := filepath.Join(filepath.Dir(file), "models", "testdata", s.DSN().Provider)
	info, err := os.Stat(providerDirPath)
	require.NoError(s.T(), err, "provider dir missing: %s", providerDirPath)
	require.True(s.T(), info.IsDir(), "provider dir is not a directory: %s", providerDirPath)

	fx := fixtures.Fixture(filepath.Join(providerDirPath, "base_refs.sql"))
	require.NoError(s.T(), fx.Apply(s.Context(), s.DB, "test"))
}
