package migrations_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	storemigrations "go.rtnl.ai/endeavor/pkg/storev2/migrations"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/x/dsn"
)

// migrationSuite verifies storev2 schema migrations apply cleanly through tidal.
type migrationSuite struct {
	tsuite.DatabaseSuite
}

// TestMigrationsSQLite applies embedded SQLite migrations through the tidal suite.
func TestMigrationsSQLite(t *testing.T) {
	runMigrationSuite(t, dsn.SQLite3, configureSQLite)
}

// TestMigrationsPostgres applies embedded Postgres migrations through the tidal suite.
func TestMigrationsPostgres(t *testing.T) {
	runMigrationSuite(t, dsn.Postgres, configurePostgres)
}

// SetupSuite enables SQLite foreign keys after migrations are applied.
func (s *migrationSuite) SetupSuite() {
	s.DatabaseSuite.SetupSuite()

	if s.DSN().Provider != dsn.SQLite3 {
		return
	}

	_, err := s.DB.ExecContext(context.Background(), "PRAGMA foreign_keys = on;")
	require.NoError(s.T(), err)
}

// TestCoreTablesExist confirms representative tables from the agentic schema exist.
func (s *migrationSuite) TestCoreTablesExist() {
	require := s.Require()
	ctx := s.Context()

	switch s.DSN().Provider {
	case dsn.SQLite3:
		var count int
		err := s.DB.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM sqlite_master
			WHERE type = 'table'
			  AND name IN ('providers', 'models', 'licenses', 'agents')`).Scan(&count)
		require.NoError(err)
		require.Equal(4, count)
	case dsn.Postgres:
		var count int
		err := s.DB.QueryRowContext(ctx, `
			SELECT COUNT(*)
			FROM information_schema.tables
			WHERE table_schema = 'public'
			  AND table_name IN ('providers', 'models', 'licenses', 'agents')`).Scan(&count)
		require.NoError(err)
		require.Equal(4, count)
	default:
		require.Fail("unexpected provider %q", s.DSN().Provider)
	}
}

func TestLoadMigrations(t *testing.T) {
	t.Run("SQLite", func(t *testing.T) {
		m, err := storemigrations.LoadMigrations(dsn.SQLite3)
		require.NoError(t, err)
		require.Len(t, m, 4)
	})

	t.Run("Postgres", func(t *testing.T) {
		m, err := storemigrations.LoadMigrations(dsn.Postgres)
		require.NoError(t, err)
		require.Len(t, m, 4)
	})

	t.Run("UnhandledProvider", func(t *testing.T) {
		_, err := storemigrations.LoadMigrations("mysql")
		require.Error(t, err)
	})
}

func configureSQLite(t *testing.T, s *migrationSuite) {
	t.Helper()

	m, err := storemigrations.LoadMigrations(dsn.SQLite3)
	require.NoError(t, err)

	s.Provider = &tsuite.SQLiteProvider{}
	s.Migrations = m
	s.Teardown = tsuite.TeardownTruncate
}

func configurePostgres(t *testing.T, s *migrationSuite) {
	t.Helper()

	m, err := storemigrations.LoadMigrations(dsn.Postgres)
	require.NoError(t, err)

	s.Provider = &tsuite.PostgresProvider{}
	s.Migrations = m
	s.Teardown = tsuite.TeardownTruncate

	_, err = s.ResolveDSN("")
	if err != nil {
		t.Fatal("postgres not configured (set POSTGRES_DATABASE_URL, TEST_DATABASE_URL, TIDAL_DATABASE_URL, DATABASE_URL, or PGHOST)")
	}
	require.NoError(t, err)
}

func runMigrationSuite(t *testing.T, provider string, configure func(*testing.T, *migrationSuite)) {
	s := &migrationSuite{}
	configure(t, s)
	tsuite.Run(t, s)
}
