package store_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
	"go.rtnl.ai/endeavor/pkg/store/sqlite"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	tsuite "go.rtnl.ai/tidal/suite"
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
	t.Skip("HORIZON REFACTOR")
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
	require.NoError(s.T(), suite.ApplyBaseRefs(s.Context(), s.DB, s.DSN().Provider))
	require.NoError(s.T(), s.Store.EnsureEnvironment())
}

// applyTestFixture loads a scenario SQL file from suite/testdata for the current test.
func (s *storeSuite) applyTestFixture(filename string) {
	s.T().Helper()
	require.NoError(s.T(), suite.ApplyFixture(s.Context(), s.DB, s.DSN().Provider, filename))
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
	conftest.LoadEnv(t)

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
