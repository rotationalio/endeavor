package conftest

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lib/pq"
	"go.rtnl.ai/endeavor/pkg/store/dsn"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
)

const testDBPrefix = "endeavor_test"

// TestDBOptions configures [OpenTestDB].
type TestDBOptions struct {
	// Fixtures loads pkg/store/postgres/testdata/*.sql after schema migration.
	Fixtures bool
}

// TestDatabaseName returns a dedicated Postgres database name for the given slug.
// Slug "shared" or empty maps to endeavor_test; otherwise endeavor_test_<slug>.
func TestDatabaseName(slug string) string {
	slug = sanitizeTestDBSlug(slug)
	if slug == "" || slug == "shared" {
		return testDBPrefix
	}
	return testDBPrefix + "_" + slug
}

// TestAdminURL returns ENDEAVOR_TEST_ADMIN_URL (maintenance database for CREATE/DROP).
// Call [LoadEnv] first so local runs can load that key from .env without other .env vars.
func TestAdminURL() (url string, ok bool) {
	u, ok := EnvVar("ENDEAVOR_TEST_ADMIN_URL")
	if !ok {
		return "", false
	}
	return normalizeAdminURL(u)
}

// RequireTestAdminURL is [TestAdminURL] or test fatal.
func RequireTestAdminURL(t *testing.T) string {
	t.Helper()
	u, ok := TestAdminURL()
	if !ok {
		t.Fatal("conftest: set ENDEAVOR_TEST_ADMIN_URL in .env (see .env.template) or in CI")
	}
	return u
}

// PingTestAdmin checks that the test Postgres server is reachable.
func PingTestAdmin(t *testing.T) {
	t.Helper()
	u := RequireTestAdminURL(t)
	db, err := sql.Open("postgres", u)
	if err != nil {
		t.Fatalf("conftest: open test admin: %v", err)
	}
	defer db.Close()
	if err = db.Ping(); err != nil {
		t.Fatalf("conftest: ping test admin: %v", err)
	}
}

// OpenTestDB drops and creates a scratch database, runs migrations, optionally loads SQL
// fixtures, and registers cleanup (close store, terminate backends, drop database).
// Returns the store and a DSN string suitable for [config.Config.DatabaseURL].
func OpenTestDB(t *testing.T, slug string, opts TestDBOptions) (*postgres.Store, string) {
	t.Helper()

	adminURL := RequireTestAdminURL(t)
	dbName := TestDatabaseName(slug)

	adminParsed, err := dsn.Parse(adminURL)
	if err != nil {
		t.Fatalf("conftest: parse admin URL: %v", err)
	}

	admin, err := sql.Open("postgres", adminParsed.String())
	if err != nil {
		t.Fatalf("conftest: open admin connection: %v", err)
	}

	storeDSN := adminParsed.Clone()
	storeDSN.Path = dbName
	storeURL := storeDSN.String()

	resetTestDatabaseWithAdmin(t, admin, dbName)

	st, err := postgres.Open(storeDSN)
	if err != nil {
		_ = admin.Close()
		t.Fatalf("conftest: open test store: %v", err)
	}

	if opts.Fixtures {
		loadPostgresTestdata(t, storeURL)
	}

	t.Cleanup(func() {
		_ = st.Close()
		_ = admin.Close()
		DropTestDatabase(t, slug)
	})

	return st, storeURL
}

// ResetTestDatabase drops and recreates the slug database and returns its store DSN.
// Caller must close any [postgres.Store] connected to that database first.
func ResetTestDatabase(t *testing.T, slug string) *dsn.DSN {
	t.Helper()
	return resetTestDatabase(t, slug)
}

// DropTestDatabase drops the slug database (terminates other sessions first).
func DropTestDatabase(t *testing.T, slug string) {
	t.Helper()
	adminURL := RequireTestAdminURL(t)
	dbName := TestDatabaseName(slug)

	admin, err := sql.Open("postgres", adminURL)
	if err != nil {
		t.Fatalf("conftest: open admin: %v", err)
	}
	defer admin.Close()

	terminateTestDBConnections(admin, dbName)
	if _, err = admin.Exec("DROP DATABASE IF EXISTS " + pq.QuoteIdentifier(dbName)); err != nil {
		t.Fatalf("conftest: drop %s: %v", dbName, err)
	}
}

// TerminateTestDB terminates other sessions on the test database so DROP can succeed.
func TerminateTestDB(t *testing.T, slug string) {
	t.Helper()
	adminURL := RequireTestAdminURL(t)
	dbName := TestDatabaseName(slug)

	admin, err := sql.Open("postgres", adminURL)
	if err != nil {
		t.Fatalf("conftest: open admin: %v", err)
	}
	defer admin.Close()
	terminateTestDBConnections(admin, dbName)
}

func resetTestDatabase(t *testing.T, slug string) *dsn.DSN {
	t.Helper()
	adminURL := RequireTestAdminURL(t)
	adminParsed, err := dsn.Parse(adminURL)
	if err != nil {
		t.Fatalf("conftest: parse admin URL: %v", err)
	}
	admin, err := sql.Open("postgres", adminParsed.String())
	if err != nil {
		t.Fatalf("conftest: open admin: %v", err)
	}
	defer admin.Close()
	dbName := TestDatabaseName(slug)
	resetTestDatabaseWithAdmin(t, admin, dbName)
	out := adminParsed.Clone()
	out.Path = dbName
	return out
}

func resetTestDatabaseWithAdmin(t *testing.T, admin *sql.DB, dbName string) {
	t.Helper()
	terminateTestDBConnections(admin, dbName)
	if _, err := admin.Exec("DROP DATABASE IF EXISTS " + pq.QuoteIdentifier(dbName)); err != nil {
		t.Fatalf("conftest: drop %s: %v", dbName, err)
	}
	if _, err := admin.Exec("CREATE DATABASE " + pq.QuoteIdentifier(dbName)); err != nil {
		t.Fatalf("conftest: create %s: %v", dbName, err)
	}
}

func terminateTestDBConnections(admin *sql.DB, dbName string) {
	_, _ = admin.Exec(
		`SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = ` + pq.QuoteLiteral(dbName) + ` AND pid <> pg_backend_pid()`)
}

func loadPostgresTestdata(t *testing.T, storeURL string) {
	t.Helper()
	conn, err := sql.Open("postgres", storeURL)
	if err != nil {
		t.Fatalf("conftest: open test db for fixtures: %v", err)
	}
	defer conn.Close()

	root := ModuleRoot(t)
	pattern := filepath.Join(root, "pkg", "store", "postgres", "testdata", "*.sql")
	paths, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatalf("conftest: list testdata: %v", err)
	}
	if len(paths) == 0 {
		t.Fatalf("conftest: no SQL under %s", pattern)
	}

	ctx := context.Background()
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("conftest: begin fixtures tx: %v", err)
	}
	defer func() { _ = tx.Rollback() }()

	for _, p := range paths {
		stmt, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("conftest: read %s: %v", p, err)
		}
		if _, err = tx.Exec(string(stmt)); err != nil {
			t.Fatalf("conftest: exec %s: %v", p, err)
		}
	}
	if err = tx.Commit(); err != nil {
		t.Fatalf("conftest: commit fixtures: %v", err)
	}
}

func normalizeAdminURL(raw string) (string, bool) {
	parsed, err := dsn.Parse(raw)
	if err != nil {
		return raw, true
	}
	if parsed.Path == "" || parsed.Path == "endeavor" || strings.HasPrefix(parsed.Path, testDBPrefix) {
		parsed.Path = "postgres"
	}
	return parsed.String(), true
}

func sanitizeTestDBSlug(slug string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(slug) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-' || r == '_':
			b.WriteRune('_')
		}
	}
	return strings.Trim(b.String(), "_")
}
