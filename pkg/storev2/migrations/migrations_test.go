package migrations_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	storemigrations "go.rtnl.ai/endeavor/pkg/storev2/migrations"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/x/dsn"
)

// ============================================================================
// Migration Tests
// ============================================================================

type expectedMigration struct {
	idx  int
	path string
}

var expectedMigrations = map[string][]expectedMigration{
	dsn.SQLite3: {
		{0, "sqlite/0001_secrets_and_grants.sql"},
		{1, "sqlite/0002_agentic_schema.sql"},
		{2, "sqlite/0003_integrations_and_mcp.sql"},
		{3, "sqlite/0004_comments_and_notifications.sql"},
	},
	dsn.Postgres: {
		{0, "postgres/0001_agentic_schema.sql"},
		{1, "postgres/0002_integrations_and_mcp.sql"},
		{2, "postgres/0003_comments_and_notifications.sql"},
		{3, "postgres/0004_secrets_and_grants.sql"},
	},
}

func TestLoadMigrations(t *testing.T) {

	for provider, migrations := range expectedMigrations {
		t.Run(provider, func(t *testing.T) {
			m, err := storemigrations.LoadMigrations(provider)
			require.NoError(t, err)
			require.Len(t, m, len(migrations))
			for _, entry := range migrations {
				require.Equal(t, entry.path, m[entry.idx].Path, "unexpected path at index %d", entry.idx)
			}
		})
	}

	t.Run("UnhandledProvider", func(t *testing.T) {
		_, err := storemigrations.LoadMigrations("mysql")
		require.Error(t, err)
	})
}

//============================================================================
// Migration Suite
//============================================================================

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

func runMigrationSuite(t *testing.T, _ string, configure func(*testing.T, *migrationSuite)) {
	s := &migrationSuite{}
	configure(t, s)
	tsuite.Run(t, s)
}
