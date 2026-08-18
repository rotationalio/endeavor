package store_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
	"go.rtnl.ai/endeavor/pkg/store/sqlite"
	tmigrations "go.rtnl.ai/tidal/migrations"
	tsuite "go.rtnl.ai/tidal/suite"
)

type expectedMigration struct {
	id   int
	path string
	name string
}

var expectedSQLiteMigrations = []expectedMigration{
	{1, "migrations/0001_secrets_and_grants.sql", "Secrets And Grants"},
	{2, "migrations/0002_agentic_schema.sql", "Agentic Schema"},
	{3, "migrations/0003_integrations_and_mcp.sql", "Integrations And Mcp"},
	{4, "migrations/0004_comments_and_notifications.sql", "Comments And Notifications"},
	{5, "migrations/0005_modality.sql", "Modality"},
	{6, "migrations/0006_oidc_and_oauth.sql", "Oidc And Oauth"},
}

var expectedPostgresMigrations = []expectedMigration{
	{1, "migrations/0001_agentic_schema.sql", "Agentic Schema"},
	{2, "migrations/0002_integrations_and_mcp.sql", "Integrations And Mcp"},
	{3, "migrations/0003_comments_and_notifications.sql", "Comments And Notifications"},
	{4, "migrations/0004_secrets_and_grants.sql", "Secrets And Grants"},
	{5, "migrations/0005_modality.sql", "Modality"},
	{6, "migrations/0006_oidc_and_oauth.sql", "Oidc And Oauth"},
}

type migrationSuite struct {
	tsuite.DatabaseSuite
	MigrationsList tmigrations.Migrations
	Expected       []expectedMigration
}

// TestStoreMigrationsSQLite verifies the SQLite migration manifest and applies it to
// a new database through the store database suite.
func TestStoreMigrationsSQLite(t *testing.T) {
	m, err := sqlite.LoadMigrations()
	require.NoError(t, err)

	s := &migrationSuite{
		MigrationsList: m,
		Expected:       expectedSQLiteMigrations,
		DatabaseSuite: tsuite.DatabaseSuite{
			Provider:   &tsuite.SQLiteProvider{},
			Migrations: m,
			Teardown:   tsuite.TeardownNone,
		},
	}
	tsuite.Run(t, s)
}

// TestStoreMigrationsPostgres verifies the Postgres migration manifest and applies it
// to a new database through the store database suite.
func TestStoreMigrationsPostgres(t *testing.T) {
	m, err := postgres.LoadMigrations()
	require.NoError(t, err)

	s := &migrationSuite{
		MigrationsList: m,
		Expected:       expectedPostgresMigrations,
		DatabaseSuite: tsuite.DatabaseSuite{
			Provider:   &tsuite.PostgresProvider{},
			Migrations: m,
			Teardown:   tsuite.TeardownNone,
		},
	}
	_, err = s.ResolveDSN("")
	require.NoError(t, err, "postgres not configured (set POSTGRES_DATABASE_URL, TEST_DATABASE_URL, TIDAL_DATABASE_URL, DATABASE_URL, or PGHOST)")

	tsuite.Run(t, s)
}

// Verifies the migration manifest matches the expected migrations.
func (s *migrationSuite) TestMigrationManifest() {
	// Validate the expected migrations are present in the migrations manifest
	// created from the migrations directory.
	require.Len(s.T(), s.MigrationsList, len(s.Expected))
	for i, want := range s.Expected {
		got := s.MigrationsList[i]
		require.Equal(s.T(), want.id, got.ID)
		require.Equal(s.T(), want.path, got.Path)
		require.Equal(s.T(), want.name, got.Name)

		sql, err := got.SQL()
		require.NoError(s.T(), err)
		require.NotEmpty(s.T(), sql)
	}

	// Retrieve the applied migrations from the database.
	rows, err := s.DB.SQLDB().QueryContext(s.Context(), "SELECT id, name FROM migrations ORDER BY id")
	require.NoError(s.T(), err)
	defer rows.Close()

	// Validate the migrations were applied in the correct order.
	for _, want := range s.Expected {
		require.True(s.T(), rows.Next(), "migration %d was not applied", want.id)

		var id int
		var name string
		require.NoError(s.T(), rows.Scan(&id, &name))
		require.Equal(s.T(), want.id, id)
		require.Equal(s.T(), want.name, name)
	}

	// Ensure there are no further rows (i.e., no unexpected migrations) and there
	// was no error scanning the rows.
	require.False(s.T(), rows.Next(), "database contains unexpected migrations")
	require.NoError(s.T(), rows.Err())
}
