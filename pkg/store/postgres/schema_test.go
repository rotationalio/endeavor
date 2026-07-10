package postgres_test

import (
	"database/sql"
	"hash/crc64"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
)

func TestAdvisoryLock(t *testing.T) {
	// Because the advisory lock ID must be globally unique across all instances of
	// endeavor (to prevent migrations from running across multiple instances), it must
	// be set to a value that is not likely to be used by any other application.
	checksum := crc64.Checksum([]byte("endeavor-database-schema-advisory-lock-id"), crc64.MakeTable(crc64.ECMA))
	require.Equal(t, int64(checksum), postgres.AdvisoryLockID)
}

// TestInitializeSchema_TracksMigrationTableRename ensures schema bootstrap can
// record migration IDs before and after migration 0015 renames the ledger table.
func TestInitializeSchema_TracksMigrationTableRename(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}

	// Setup test database and connections.
	conftest.LoadEnv(t)
	conftest.PingTestAdmin(t)
	dbURL := conftest.ResetTestDatabase(t, "schema_migrations_rename")
	t.Cleanup(func() { conftest.DropTestDatabase(t, "schema_migrations_rename") })

	// Open a connection to the test database, causing the migrations to be applied.
	st, err := postgres.Open(dbURL)
	require.NoError(t, err)
	require.NoError(t, st.Close())

	// Open a connection to the test database via the standard library
	// database/sql package so the store is bypassed this time.
	conn, err := sql.Open("pgx", dbURL.String())
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, conn.Close())
	})

	// The runtime should end with only migrations_v1 present.
	var hasLegacy bool
	require.NoError(t, conn.QueryRow(`SELECT to_regclass('migrations') IS NOT NULL`).Scan(&hasLegacy))
	require.False(t, hasLegacy)

	var hasV1 bool
	require.NoError(t, conn.QueryRow(`SELECT to_regclass('migrations_v1') IS NOT NULL`).Scan(&hasV1))
	require.True(t, hasV1)

	// Ensure the migrations table contains the correct number of migrations.
	migrations, err := postgres.Migrations()
	require.NoError(t, err)
	var applied int
	require.NoError(t, conn.QueryRow(`SELECT COUNT(*) FROM migrations_v1`).Scan(&applied))
	require.Equal(t, len(migrations), applied)
}
