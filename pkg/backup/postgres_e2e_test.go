// Package backup_test contains integration tests for pkg/backup against a real Postgres
// server. Tests that need a dedicated database or full stack use [testing.Short] skips
// and ENDEAVOR_DATABASE_URL; see [TestMain] for shared setup.
package backup_test

import (
	"bytes"
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/gimlet/auth/authtest"

	"go.rtnl.ai/endeavor/pkg/backup"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/dsn"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
	"go.rtnl.ai/endeavor/pkg/store/txn"
)

//go:embed testdata/e2eseed.sql
var e2eSeedSQL string

const e2eDBName = "endeavor_backup_e2e"

// e2eBootstrap prepares temp blobs + global [config.Set] for integration tests.
// It returns the blob temp directory path for cleanup by [TestMain].
//
// testify/require is only available inside tests that receive *testing.T; TestMain
// must signal bootstrap failure with a returned error and process exit per the Go contract.
func e2eBootstrap() (blobDir string, err error) {
	_, thisFile, _, ok := runtime.Caller(1)
	if !ok {
		return "", errors.New("e2e: runtime.Caller failed")
	}
	testDir := filepath.Dir(thisFile)
	// Best-effort .env: may be absent in CI or shallow checkouts; ignore load errors.
	_ = os.Setenv("ENDEAVOR_STATIC_ROOT", filepath.Join(testDir, "..", "..", "pkg", "web", "static"))
	_ = godotenv.Load(filepath.Join(testDir, "..", "..", ".env"))

	blobDir, err = os.MkdirTemp("", "endeavor-backup-e2e-blobs")
	if err != nil {
		return "", fmt.Errorf("e2e: blobs temp dir: %w", err)
	}

	gin.SetMode(gin.TestMode)
	staticRoot := filepath.Clean(filepath.Join(testDir, "..", "..", "pkg", "web", "static"))

	conf := config.Config{
		Mode:         gin.TestMode,
		BindAddr:     "127.0.0.1:0",
		Origin:       "http://localhost:8080",
		AllowOrigins: []string{"http://localhost:8080"},
		DatabaseURL:  "postgres://localhost/postgres?sslmode=disable",
		Static: config.StaticConfig{
			Serve: false,
			Root:  staticRoot,
			URL:   "https://cdn.example.com/static/",
		},
		Auth: config.AuthConfig{
			QuarterdeckURL: "http://127.0.0.1:9",
			Audience:       authtest.Audience,
		},
		CSRF: config.CSRFConfig{CookieTTL: 15 * time.Minute, Secret: ""},
		Inference: config.InferenceConfig{
			EndpointURL: "mock://",
			APIKey:      "apikey",
		},
		Radish:    config.RadishConfig{Workers: 1, QueueSize: 0},
		MCP:       config.MCPConfig{RefreshControllerInterval: time.Minute, IntegrationRefreshInterval: time.Second},
		Telemetry: config.TelemetryConfig{Enabled: false},
		Blobs:     blobs.Config{URI: "file://" + filepath.ToSlash(blobDir)},
		Compass: config.CompassConfig{
			Base:    "http://localhost:8000/",
			Timeout: 150 * time.Second,
		},
		Backup: config.BackupConfig{EnableAPI: false},
	}
	conf, err = conf.Mark()
	if err != nil {
		_ = os.RemoveAll(blobDir)
		return "", fmt.Errorf("e2e: config.Mark: %w", err)
	}
	config.Set(conf)
	return blobDir, nil
}

// TestMain runs [e2eBootstrap] then executes all tests in the package.
func TestMain(m *testing.M) {
	blobDir, err := e2eBootstrap()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(blobDir)
	os.Exit(code)
}

// TestE2E_backupRestore_roundTrip seeds an isolated database, backs up to a ZIP,
// recreates the database empty, restores with truncate-replace, and compares row JSON
// for every registry table before and after so operators get confidence the pipeline is lossless.
func TestE2E_backupRestore_roundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	loadE2EEnv(t)
	dsnStr := os.Getenv("ENDEAVOR_DATABASE_URL")
	if dsnStr == "" {
		t.Skip("ENDEAVOR_DATABASE_URL not set")
	}

	ctx := context.Background()

	// Setup: admin connection to postgres database for CREATE DATABASE.
	base, err := dsn.Parse(dsnStr)
	require.NoError(t, err)

	admin := base.Clone()
	admin.Path = "postgres"
	adminConn, err := sql.Open("postgres", admin.String())
	require.NoError(t, err)
	defer adminConn.Close()

	_, _ = adminConn.Exec("DROP DATABASE IF EXISTS " + e2eDBName)
	_, err = adminConn.Exec("CREATE DATABASE " + e2eDBName)
	require.NoError(t, err)
	defer func() { _, _ = adminConn.Exec("DROP DATABASE IF EXISTS " + e2eDBName) }()

	// Setup: dedicated empty DB + migrations applied via postgres.Open.
	clone := base.Clone()
	clone.Path = e2eDBName
	st, err := postgres.Open(clone)
	require.NoError(t, err)
	stClosed := false
	defer func() {
		if !stClosed {
			_ = st.Close()
		}
	}()

	seedConn, err := sql.Open("postgres", clone.String())
	require.NoError(t, err)
	_, err = seedConn.Exec(e2eSeedSQL)
	require.NoError(t, err)
	require.NoError(t, seedConn.Close())

	// Snapshot all registry tables after SQL seed (golden for post-restore compare).
	before := snapshotRegistry(t, ctx, st)

	// Act: write backup ZIP to disk (includes post-write Validate inside Backuper.Run).
	tmp := filepath.Join(t.TempDir(), "e2e.endb.zip")
	out, err := os.Create(tmp)
	require.NoError(t, err)
	b := backup.Backuper{Store: st, IncludeMedia: false, SourceDSNHint: clone.String()}
	require.NoError(t, b.Run(ctx, out))
	require.NoError(t, out.Close())

	ra, err := os.Open(tmp)
	require.NoError(t, err)
	defer ra.Close()
	stSize, err := ra.Stat()
	require.NoError(t, err)
	valRep, err := backup.Validate(ctx, ra, stSize.Size(), tmp)
	require.NoError(t, err)
	require.True(t, valRep.OK, "post-backup archive must validate clean")
	require.Empty(t, valRep.Errors)
	require.NoError(t, ra.Close())

	// Drop and recreate empty DB so restore exercises full truncate-replace path.
	require.NoError(t, st.Close())
	stClosed = true

	_, _ = adminConn.Exec(
		`SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = ` + pq.QuoteLiteral(e2eDBName) + ` AND pid <> pg_backend_pid()`)
	_, err = adminConn.Exec("DROP DATABASE IF EXISTS " + e2eDBName)
	require.NoError(t, err)
	_, err = adminConn.Exec("CREATE DATABASE " + e2eDBName)
	require.NoError(t, err)

	// Act: restore archive into fresh store.
	st2, err := postgres.Open(clone)
	require.NoError(t, err)
	defer st2.Close()

	ra2, err := os.Open(tmp)
	require.NoError(t, err)
	defer ra2.Close()
	st2Size, err := ra2.Stat()
	require.NoError(t, err)

	r := backup.Restorer{Store: st2, Mode: txn.ModeTruncateReplace, DryRun: false}
	_, err = r.Run(ctx, ra2, st2Size.Size())
	require.NoError(t, err)

	// Assert: row-for-row JSON equality across registry after round-trip.
	after := snapshotRegistry(t, ctx, st2)
	require.Equal(t, before, after)

	// Assert: materialized view refresh path did not leave DB broken.
	require.NoError(t, st2.ExecMaintenance(ctx, `SELECT 1 FROM dashboard_summary LIMIT 1`))
}

// TestE2E_restorer_dryRun checks that dry-run restore validates and scans JSONL without mutating the live DB.
func TestE2E_restorer_dryRun(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	loadE2EEnv(t)
	dsnStr := os.Getenv("ENDEAVOR_DATABASE_URL")
	if dsnStr == "" {
		t.Skip("ENDEAVOR_DATABASE_URL not set")
	}
	ctx := context.Background()
	st, err := store.Open(dsnStr)
	require.NoError(t, err)
	defer st.Close()

	// Snapshot before dry run so we can prove no row changed (dry run must not write).
	before := snapshotRegistry(t, ctx, st)

	// Setup: backup from live DB to a temp file.
	tmp := filepath.Join(t.TempDir(), "dry.endb.zip")
	out, err := os.Create(tmp)
	require.NoError(t, err)
	b := backup.Backuper{Store: st, IncludeMedia: false, SourceDSNHint: dsnStr}
	require.NoError(t, b.Run(ctx, out))
	require.NoError(t, out.Close())

	ra, err := os.Open(tmp)
	require.NoError(t, err)
	defer ra.Close()
	sz, err := ra.Stat()
	require.NoError(t, err)

	// Act: dry-run parses JSONL and runs restore validation only; it must not apply writes.
	r := backup.Restorer{Store: st, Mode: txn.ModeTruncateReplace, DryRun: true}
	_, err = r.Run(ctx, ra, sz.Size())
	require.NoError(t, err)

	// Assert: database content unchanged vs pre-dry-run snapshot (same contract as round-trip JSON compare).
	after := snapshotRegistry(t, ctx, st)
	require.Equal(t, before, after)
}

// TestE2E_restore_schemaMismatch asserts restore refuses an archive whose schema_version
// does not match the target database (operators see [backup.ErrSchemaMismatch]).
func TestE2E_restore_schemaMismatch(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	loadE2EEnv(t)
	dsnStr := os.Getenv("ENDEAVOR_DATABASE_URL")
	if dsnStr == "" {
		t.Skip("ENDEAVOR_DATABASE_URL not set")
	}
	ctx := context.Background()
	st, err := store.Open(dsnStr)
	require.NoError(t, err)
	defer st.Close()

	// Setup: valid ZIP but impossible schema_version vs any real migrated DB.
	m := manifestAllEmptyTables(t, 999999)
	z := writeEndbZip(t, m, nil)

	// Act + assert.
	r := backup.Restorer{Store: st, Mode: txn.ModeTruncateReplace}
	_, runErr := r.Run(ctx, bytes.NewReader(z), int64(len(z)))
	require.Error(t, runErr)
	require.True(t, errors.Is(runErr, backup.ErrSchemaMismatch), "got %v", runErr)
}

// TestE2E_restore_unknownModelVersion asserts restore rejects an unsupported model_version in the manifest.
func TestE2E_restore_unknownModelVersion(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	loadE2EEnv(t)
	dsnStr := os.Getenv("ENDEAVOR_DATABASE_URL")
	if dsnStr == "" {
		t.Skip("ENDEAVOR_DATABASE_URL not set")
	}
	ctx := context.Background()
	st, err := store.Open(dsnStr)
	require.NoError(t, err)
	defer st.Close()

	// Setup: manifest model_version not supported by this binary.
	m := manifestAllEmptyTables(t, 1)
	m.ModelVersion = "v0-not-real"
	hashes := make([]string, 0, len(models.Registry()))
	for _, e := range models.Registry() {
		hashes = append(hashes, m.Tables[e.Table].SHA256)
	}
	m.ArchiveSHA256 = archiveSHA256FromTableHashes(t, hashes)
	z := writeEndbZip(t, m, nil)

	// Act + assert.
	r := backup.Restorer{Store: st, Mode: txn.ModeTruncateReplace}
	_, runErr := r.Run(ctx, bytes.NewReader(z), int64(len(z)))
	require.Error(t, runErr)
	require.True(t, errors.Is(runErr, backup.ErrUnknownModelVersion), "got %v", runErr)
}

// TestE2E_restore_requireEmptyFailsWhenPopulated restores once, then proves require-empty
// mode fails when the database already holds rows from that archive.
func TestE2E_restore_requireEmptyFailsWhenPopulated(t *testing.T) {
	// Skip test if running in short mode.
	if testing.Short() {
		t.Skip("integration test")
	}
	loadE2EEnv(t)
	// Get the database connection string from environment; skip if absent.
	dsnStr := os.Getenv("ENDEAVOR_DATABASE_URL")
	if dsnStr == "" {
		t.Skip("ENDEAVOR_DATABASE_URL not set")
	}
	ctx := context.Background()

	// Parse the DSN and prepare admin connection for database setup/teardown.
	base, err := dsn.Parse(dsnStr)
	require.NoError(t, err)
	admin := base.Clone()
	admin.Path = "postgres"
	adminConn, err := sql.Open("postgres", admin.String())
	require.NoError(t, err)
	defer adminConn.Close()

	// Drop existing test database if present, then create a fresh one.
	_, _ = adminConn.Exec("DROP DATABASE IF EXISTS " + e2eDBName)
	_, err = adminConn.Exec("CREATE DATABASE " + e2eDBName)
	require.NoError(t, err)

	// Schedule database cleanup after test completes.
	defer func() { _, _ = adminConn.Exec("DROP DATABASE IF EXISTS " + e2eDBName) }()

	// Connect to the fresh database for the test run.
	clone := base.Clone()
	clone.Path = e2eDBName
	st, err := postgres.Open(clone)
	require.NoError(t, err)
	defer st.Close()

	// Seed the test database schema and data.
	seedConn, err := sql.Open("postgres", clone.String())
	require.NoError(t, err)
	_, err = seedConn.Exec(e2eSeedSQL)
	require.NoError(t, err)
	require.NoError(t, seedConn.Close())

	// Create a new backup archive from the seeded test database.
	tmp := filepath.Join(t.TempDir(), "req.endb.zip")
	out, err := os.Create(tmp)
	require.NoError(t, err)
	b := backup.Backuper{Store: st, IncludeMedia: false, SourceDSNHint: clone.String()}
	require.NoError(t, b.Run(ctx, out))
	require.NoError(t, out.Close())

	// Open the backup archive for restore attempts below.
	ra, err := os.Open(tmp)
	require.NoError(t, err)
	defer ra.Close()
	sz, err := ra.Stat()
	require.NoError(t, err)

	// First restore succeeds (empty target).
	r1 := backup.Restorer{Store: st, Mode: txn.ModeTruncateReplace}
	_, err = r1.Run(ctx, ra, sz.Size())
	require.NoError(t, err)

	// Second pass with require-empty must see non-empty tables and fail with ErrTargetNotEmpty.
	_, err = ra.Seek(0, io.SeekStart)
	require.NoError(t, err)
	r2 := backup.Restorer{Store: st, Mode: txn.ModeRequireEmpty}
	_, err = r2.Run(ctx, ra, sz.Size())
	require.Error(t, err)
	require.ErrorIs(t, err, backup.ErrTargetNotEmpty)
}

// TestE2E_restore_modesUpsertAndSkip runs the same archive twice under upsert then skip-existing
// to show idempotent replays do not error when rows already exist and do not corrupt data.
func TestE2E_restore_modesUpsertAndSkip(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	loadE2EEnv(t)
	dsnStr := os.Getenv("ENDEAVOR_DATABASE_URL")
	if dsnStr == "" {
		t.Skip("ENDEAVOR_DATABASE_URL not set")
	}
	ctx := context.Background()
	st, err := store.Open(dsnStr)
	require.NoError(t, err)
	defer st.Close()

	// Baseline after backup: replays must leave row JSON identical (not only "no error").
	before := snapshotRegistry(t, ctx, st)

	tmp := filepath.Join(t.TempDir(), "modes.endb.zip")
	out, err := os.Create(tmp)
	require.NoError(t, err)
	b := backup.Backuper{Store: st, IncludeMedia: false, SourceDSNHint: dsnStr}
	require.NoError(t, b.Run(ctx, out))
	require.NoError(t, out.Close())

	ra, err := os.Open(tmp)
	require.NoError(t, err)
	defer ra.Close()
	sz, err := ra.Stat()
	require.NoError(t, err)

	// Replay #1: upsert merges same primary keys without error.
	rUpsert := backup.Restorer{Store: st, Mode: txn.ModeUpsert}
	_, err = rUpsert.Run(ctx, ra, sz.Size())
	require.NoError(t, err)
	afterUpsert := snapshotRegistry(t, ctx, st)
	require.Equal(t, before, afterUpsert, "upsert of identical archive must not change stored rows")

	// Replay #2: skip-existing ignores duplicate keys.
	_, err = ra.Seek(0, io.SeekStart)
	require.NoError(t, err)
	rSkip := backup.Restorer{Store: st, Mode: txn.ModeSkipExisting}
	_, err = rSkip.Run(ctx, ra, sz.Size())
	require.NoError(t, err)
	afterSkip := snapshotRegistry(t, ctx, st)
	require.Equal(t, before, afterSkip, "skip-existing replay must not change stored rows")
}

//===========================================================================
// Helper Functions
//===========================================================================

// loadE2EEnv sets static root and attempts to load ../../.env from the package working directory.
// That load is best effort (file may be missing); failures are logged only so tests can still use
// env vars injected by the runner or skip when ENDEAVOR_DATABASE_URL is unset.
func loadE2EEnv(t *testing.T) {
	t.Helper()
	_ = os.Setenv("ENDEAVOR_STATIC_ROOT", filepath.Join("..", "..", "pkg", "web", "static"))
	if err := godotenv.Load(filepath.Join("..", "..", ".env")); err != nil {
		t.Logf("could not load .env: %v", err)
	}
}

// snapshotRegistry returns per-table row JSON in registry order for comparing backup/restore outcomes.
func snapshotRegistry(t *testing.T, ctx context.Context, st store.Store) map[string][]json.RawMessage {
	t.Helper()
	pg := st.(*postgres.Store)

	// Repeatable-read snapshot so Iterate sees a consistent picture across tables.
	tx, err := pg.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	require.NoError(t, err)
	defer tx.Rollback()
	out := make(map[string][]json.RawMessage)
	for _, e := range models.Registry() {
		var rows []json.RawMessage
		err := tx.Iterate(ctx, e.Table, func(m models.Model) error {
			b, mErr := json.Marshal(m)
			if mErr != nil {
				return mErr
			}
			rows = append(rows, json.RawMessage(b))
			return nil
		})
		require.NoError(t, err)
		out[e.Table] = rows
	}
	return out
}
