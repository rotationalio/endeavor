package models_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/storev2/postgres"
	"go.rtnl.ai/endeavor/pkg/storev2/sqlite"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/tidal/suite/fixtures"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/dsn"
)

//=============================================================================
// Fixtures / Constants
//=============================================================================

var (
	mvULID     = ulid.ULID{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f, 0x10}
	mvNullULID = ulid.NullULID{ULID: mvULID, Valid: true}
	mvCreated  = time.Date(2026, 1, 2, 15, 16, 17, 0, time.UTC).Truncate(time.Millisecond)
	mvModified = time.Date(2026, 2, 3, 16, 17, 18, 0, time.UTC).Truncate(time.Millisecond)
	// mvInt       = int64(42)
	// mvIntNull   = sql.NullInt64{Int64: mvInt, Valid: true}
	// mvFloat = float64(3.14)
	// mvFloatNull = sql.NullFloat64{Float64: mvFloat, Valid: true}
	// mvString    = "test"
	mvBase = tidal.BaseModel{ID: mvULID, Created: mvCreated, Modified: mvModified}
)

//=============================================================================
// Helper Functions
//=============================================================================

// Verify that a BaseModel is prepared correctly for the given operation.
func assertBaseModelPrepared(t *testing.T, base *tidal.BaseModel, op tidal.Operation) {
	t.Helper()

	require.False(t, base.ID.IsZero(), "ID should be set but is %q", base.ID)
	require.False(t, base.Created.IsZero(), "Created should be set but is %q", base.Created)
	require.False(t, base.Modified.IsZero(), "Modified should be set but is %q", base.Modified)

	if op == tidal.Create {
		require.Equal(t, base.Created, base.Modified, "Created and Modified should be the same on create")
	}

	if op == tidal.Update {
		require.True(t, base.Modified.After(base.Created), "Modified should be after than Created on update")
	}
}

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

	_, file, _, ok := runtime.Caller(0)
	require.True(s.T(), ok, "could not resolve fixture path")

	// Ensure the provider directory exists and is a directory.
	providerDirPath := filepath.Join(filepath.Dir(file), "testdata", s.DSN().Provider)
	info, err := os.Stat(providerDirPath)
	require.NoError(s.T(), err, "provider dir missing: %s", providerDirPath)
	require.True(s.T(), info.IsDir(), "provider dir is not a directory: %s", providerDirPath)

	// Load the base references fixture for the provider.
	fx := fixtures.Fixture(filepath.Join(providerDirPath, "base_refs.sql"))
	require.NoError(s.T(), fx.Apply(s.Context(), s.DB, "test"))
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
