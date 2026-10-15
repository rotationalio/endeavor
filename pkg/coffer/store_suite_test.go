package coffer_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
	"go.rtnl.ai/endeavor/pkg/store/sqlite"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/x/dsn"
)

// cofferSuite runs coffer package integration tests against migrated databases.
type cofferSuite struct {
	tsuite.DatabaseSuite
	Store *store.Store
}

// TestCofferSQLite runs coffer integration tests against SQLite.
func TestCofferSQLite(t *testing.T) {
	runCofferSuite(t, dsn.SQLite3, configureCofferSQLite)
}

// TestCofferPostgres runs coffer integration tests against Postgres.
func TestCofferPostgres(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	runCofferSuite(t, dsn.Postgres, configureCofferPostgres)
}

// SetupSuite opens a production storev2 against the suite database.
func (s *cofferSuite) SetupSuite() {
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
func (s *cofferSuite) TearDownSuite() {
	if s.Store != nil {
		require.NoError(s.T(), s.Store.Close())
		s.Store = nil
	}
	s.DatabaseSuite.TearDownSuite()
}

// SetupTest reloads shared reference rows after suite truncation.
func (s *cofferSuite) SetupTest() {
	s.DatabaseSuite.SetupTest()
	require.NoError(s.T(), suite.ApplyBaseRefs(s.Context(), s.DB, s.DSN().Provider))
}

// TestSecretHoldConforms runs hold conformance against the suite store.
func (s *cofferSuite) TestSecretHoldConforms() {
	runSecretHoldConformsIntegration(s.T(), s.Store)
}

// TestRetireEndToEnd runs dry-run and live retire against the suite store.
func (s *cofferSuite) TestRetireEndToEnd() {
	runRetireIntegration(s.T(), s.Store,
		config.CofferKey(conftest.TestCofferDefaultPEM),
		config.CofferKey(conftest.TestCofferKey2PEM),
	)
}

// configureCofferSQLite prepares the suite for SQLite-backed coffer tests.
func configureCofferSQLite(t *testing.T, s *cofferSuite, m tsuite.Migrations) {
	t.Helper()
	s.Provider = &tsuite.SQLiteProvider{}
	s.Migrations = m
	s.Teardown = tsuite.TeardownTruncate
}

// configureCofferPostgres prepares the suite for Postgres-backed coffer tests.
func configureCofferPostgres(t *testing.T, s *cofferSuite, m tsuite.Migrations) {
	t.Helper()
	s.Provider = &tsuite.PostgresProvider{}
	s.Migrations = m
	s.Teardown = tsuite.TeardownTruncate

	if _, err := s.ResolveDSN(""); err != nil {
		t.Fatal("postgres not configured (set POSTGRES_DATABASE_URL, TEST_DATABASE_URL, TIDAL_DATABASE_URL, DATABASE_URL, or PGHOST)")
	}
}

// runCofferSuite loads migrations, configures provider, and runs coffer suite tests.
func runCofferSuite(t *testing.T, provider string, configure func(*testing.T, *cofferSuite, tsuite.Migrations)) {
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

	s := &cofferSuite{}
	configure(t, s, m)
	tsuite.Run(t, s)
}
