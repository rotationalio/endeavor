package models_test

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	store "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/postgres"
	"go.rtnl.ai/endeavor/pkg/storev2/sqlite"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/tidal/model"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/x/dsn"
)

//=============================================================================
// Model Conformance Test Suite
//=============================================================================

// modelSuite runs model conformance tests against a migrated database.
type modelSuite struct {
	tsuite.DatabaseSuite
}

// TestModelsSQLite runs model CRUD conformance tests against SQLite.
func TestModelsSQLite(t *testing.T) {
	runModelSuite(t, dsn.SQLite3, configureSQLite)
}

// TestModelsPostgres runs model CRUD conformance tests against Postgres.
func TestModelsPostgres(t *testing.T) {
	runModelSuite(t, dsn.Postgres, configurePostgres)
}

// SetupSuite applies provider-specific settings after migrations.
func (s *modelSuite) SetupSuite() {
	s.DatabaseSuite.SetupSuite()

	if s.DSN().Provider == dsn.SQLite3 {
		// Keep SQLite teardown and pragmas on one connection.
		s.DB.SetMaxOpenConns(1)
		s.DB.SetMaxIdleConns(1)
	}
}

// SetupTest applies shared SQL fixtures for deterministic FK rows.
func (s *modelSuite) SetupTest() {
	s.DatabaseSuite.SetupTest()
	require.NoError(s.T(), suite.ApplyBaseRefs(s.Context(), s.DB, s.DSN().Provider))
}

// configureSQLite prepares the suite for SQLite-backed tests.
func configureSQLite(t *testing.T, s *modelSuite, m tsuite.Migrations) {
	t.Helper()
	s.Provider = &tsuite.SQLiteProvider{}
	s.Migrations = m
	s.Teardown = tsuite.TeardownTruncate
}

// configurePostgres prepares the suite for Postgres-backed tests.
func configurePostgres(t *testing.T, s *modelSuite, m tsuite.Migrations) {
	t.Helper()
	s.Provider = &tsuite.PostgresProvider{}
	s.Migrations = m
	s.Teardown = tsuite.TeardownTruncate

	_, err := s.ResolveDSN("")
	require.NoError(t, err, "postgres not configured (set POSTGRES_DATABASE_URL, TEST_DATABASE_URL, TIDAL_DATABASE_URL, DATABASE_URL, or PGHOST)")
}

// runModelSuite loads migrations, configures the provider, and runs model suite tests.
func runModelSuite(t *testing.T, provider string, configure func(*testing.T, *modelSuite, tsuite.Migrations)) {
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

	s := &modelSuite{}
	configure(t, s, m)
	tsuite.Run(t, s)
}

//=============================================================================
// Composite Round Trip
//=============================================================================

// testCompositeRoundTrip exercises create/retrieve/delete through [store.Composite].
func testCompositeRoundTrip[M model.Model](
	s *modelSuite,
	table string,
	keyNames []string,
	newRow func() M,
	keyArgs func(M) []sql.NamedArg,
) {
	tx := s.BeginTx(nil)

	c := store.NewComposite[M](table, keyNames...)
	row := newRow()
	_, err := c.Create(tx, row)
	s.Require().NoError(err)

	_, err = c.Retrieve(tx, keyArgs(row)...)
	s.Require().NoError(err)

	_, err = c.Delete(tx, keyArgs(row)...)
	s.Require().NoError(err)

	s.Require().NoError(tx.Commit())
}
