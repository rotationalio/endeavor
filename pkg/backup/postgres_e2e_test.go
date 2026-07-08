// Package backup_test contains integration tests for pkg/backup against a real Postgres
// server. Tests that need a dedicated database or full stack use [testing.Short] skips
// and ENDEAVOR_TEST_ADMIN_URL; see [TestMain] for shared setup. Per-test DBs use [conftest.OpenTestDB].
package backup_test

import (
	"bytes"
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/gimlet/auth/authtest"

	"go.rtnl.ai/endeavor/pkg/backup"
	"go.rtnl.ai/endeavor/pkg/blobs"
	clirunners "go.rtnl.ai/endeavor/pkg/cli"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
	"go.rtnl.ai/endeavor/pkg/store/txn"
)

//go:embed testdata/e2eseed.sql
var e2eSeedSQL string

const e2eDBSlug = "backup_e2e"
const e2eV1V2DumpEnvVar = "ENDEAVOR_E2E_DUMP_V1V2"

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

	blobDir, err = os.MkdirTemp("", "endeavor-backup-e2e-blobs")
	if err != nil {
		return "", fmt.Errorf("e2e: blobs temp dir: %w", err)
	}

	gin.SetMode(gin.TestMode)
	staticRoot := filepath.Clean(filepath.Join(testDir, "..", "..", "pkg", "web", "static"))

	conf := conftest.Unmarked()
	conf.BindAddr = "127.0.0.1:0"
	conf.DatabaseURL = "postgres://localhost/postgres?sslmode=disable"
	conf.Static = config.StaticConfig{
		Serve: false,
		Root:  staticRoot,
		URL:   "https://cdn.example.com/static/",
	}
	conf.Auth.QuarterdeckURL = "http://127.0.0.1:9"
	conf.Auth.Audience = authtest.Audience
	conf.Telemetry.Enabled = false
	conf.Blobs = blobs.Config{URI: "file://" + filepath.ToSlash(blobDir)}
	conf.Backup = config.BackupConfig{EnableAPI: false}

	if err = config.Set(conf); err != nil {
		_ = os.RemoveAll(blobDir)
		return "", fmt.Errorf("e2e: config.Set: %w", err)
	}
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
	conftest.LoadEnv(t)
	t.Cleanup(func() { conftest.DropTestDatabase(t, e2eDBSlug) })

	ctx := context.Background()

	clone := conftest.ResetTestDatabase(t, e2eDBSlug)
	st, err := postgres.Open(clone)
	require.NoError(t, err)
	stClosed := false
	defer func() {
		if !stClosed {
			_ = st.Close()
		}
	}()

	seedConn, err := sql.Open("pgx", clone.String())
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
	_, err = b.Run(ctx, out)
	require.NoError(t, err)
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

	clone = conftest.ResetTestDatabase(t, e2eDBSlug)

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
	_, err = st2.ExecContext(ctx, `SELECT 1 FROM dashboard_summary_v1 LIMIT 1`)
	require.NoError(t, err)
}

// TestE2E_restorer_dryRun checks that dry-run restore validates and scans JSONL without mutating the live DB.
func TestE2E_restorer_dryRun(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	conftest.LoadEnv(t)
	st, dsnStr := conftest.OpenTestDB(t, "backup_dryrun", conftest.TestDBOptions{})
	ctx := context.Background()

	// Snapshot before dry run so we can prove no row changed (dry run must not write).
	before := snapshotRegistry(t, ctx, st)

	// Setup: backup from live DB to a temp file.
	tmp := filepath.Join(t.TempDir(), "dry.endb.zip")
	out, err := os.Create(tmp)
	require.NoError(t, err)
	b := backup.Backuper{Store: st, IncludeMedia: false, SourceDSNHint: dsnStr}
	_, err = b.Run(ctx, out)
	require.NoError(t, err)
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
	conftest.LoadEnv(t)
	st, _ := conftest.OpenTestDB(t, "backup_schema", conftest.TestDBOptions{})
	ctx := context.Background()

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
	conftest.LoadEnv(t)
	st, _ := conftest.OpenTestDB(t, "backup_modelver", conftest.TestDBOptions{})
	ctx := context.Background()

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
	conftest.LoadEnv(t)
	t.Cleanup(func() { conftest.DropTestDatabase(t, e2eDBSlug) })
	ctx := context.Background()

	clone := conftest.ResetTestDatabase(t, e2eDBSlug)
	st, err := postgres.Open(clone)
	require.NoError(t, err)
	defer st.Close()

	// Seed the test database schema and data.
	seedConn, err := sql.Open("pgx", clone.String())
	require.NoError(t, err)
	_, err = seedConn.Exec(e2eSeedSQL)
	require.NoError(t, err)
	require.NoError(t, seedConn.Close())

	// Create a new backup archive from the seeded test database.
	tmp := filepath.Join(t.TempDir(), "req.endb.zip")
	out, err := os.Create(tmp)
	require.NoError(t, err)
	b := backup.Backuper{Store: st, IncludeMedia: false, SourceDSNHint: clone.String()}
	_, err = b.Run(ctx, out)
	require.NoError(t, err)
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

	// Second pass with require-empty must see non-empty tables and fail with endeavorerrs.ErrTargetNotEmpty.
	_, err = ra.Seek(0, io.SeekStart)
	require.NoError(t, err)
	r2 := backup.Restorer{Store: st, Mode: txn.ModeRequireEmpty}
	_, err = r2.Run(ctx, ra, sz.Size())
	require.Error(t, err)
	require.ErrorIs(t, err, errors.ErrTargetNotEmpty)
}

// TestE2E_restore_modesUpsertAndSkip runs the same archive twice under upsert then skip-existing
// to show idempotent replays do not error when rows already exist and do not corrupt data.
func TestE2E_restore_modesUpsertAndSkip(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	conftest.LoadEnv(t)
	st, dsnStr := conftest.OpenTestDB(t, "backup_modes", conftest.TestDBOptions{})
	ctx := context.Background()

	// Baseline after backup: replays must leave row JSON identical (not only "no error").
	before := snapshotRegistry(t, ctx, st)

	tmp := filepath.Join(t.TempDir(), "modes.endb.zip")
	out, err := os.Create(tmp)
	require.NoError(t, err)
	b := backup.Backuper{Store: st, IncludeMedia: false, SourceDSNHint: dsnStr}
	_, err = b.Run(ctx, out)
	require.NoError(t, err)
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

// TestE2E_cliMigrateV1ToV2 ensures the one-step CLI migration runner delegates
// through backup + restore(--to-version=v2) and succeeds on the full v1 e2e
// fixture set.
//
// Set ENDEAVOR_E2E_DUMP_V1V2=1 to dump translated v2 table rows to
// ./tmp/v1v2dump/ for manual inspection while iterating on migration behavior.
func TestE2E_cliMigrateV1ToV2(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	conftest.LoadEnv(t)
	_, dsnStr := conftest.OpenTestDB(t, "backup_migrate_v1_to_v2", conftest.TestDBOptions{})
	ctx := context.Background()

	seedConn, err := sql.Open("pgx", dsnStr)
	require.NoError(t, err)
	_, err = seedConn.Exec(e2eSeedSQL)
	require.NoError(t, err)

	// Use real coffer materialization in migration tests.
	conf, err := config.Get()
	require.NoError(t, err)
	prevConf := conf
	conf.DatabaseURL = dsnStr
	if key, ok := conftest.OpenRouterAPIKey(); ok {
		conf.Inference.APIKey = key
	}
	if endpoint, ok := conftest.OpenRouterEndpointURL(); ok {
		conf.Inference.EndpointURL = endpoint
	}
	conf.Coffer.Enabled = true
	conf.Coffer.Keys = map[string]config.CofferKey{
		coffer.DefaultNamespace: config.CofferKey(conftest.TestCofferDefaultPEM),
	}
	require.NoError(t, config.Set(conf))
	t.Cleanup(func() {
		require.NoError(t, config.Set(prevConf))
	})

	v1Count := func(table string) int {
		t.Helper()
		var count int
		require.NoError(t, seedConn.QueryRow(fmt.Sprintf(`SELECT COUNT(*) FROM %s`, table)).Scan(&count))
		return count
	}
	v1BaselineCounts := map[string]int{
		"users_v1":          v1Count("users_v1"),
		"agents_v1":         v1Count("agents_v1"),
		"tasks_v1":          v1Count("tasks_v1"),
		"metrics_v1":        v1Count("metrics_v1"),
		"reviews_v1":        v1Count("reviews_v1"),
		"integrations_v1":   v1Count("integrations_v1"),
		"mcp_prompts_v1":    v1Count("mcp_prompts_v1"),
		"mcp_resources_v1":  v1Count("mcp_resources_v1"),
		"mcp_tools_v1":      v1Count("mcp_tools_v1"),
		"comments_v1":       v1Count("comments_v1"),
		"media_v1":          v1Count("media_v1"),
		"notifications_v1":  v1Count("notifications_v1"),
		"coffer_keys_v1":    v1Count("coffer_keys_v1"),
		"coffer_secrets_v1": v1Count("coffer_secrets_v1"),
	}
	require.NoError(t, seedConn.Close())

	err = clirunners.RunDBMigrateV1ToV2(ctx, clirunners.DBMigrateV1ToV2Options{
		DSN:          dsnStr,
		IncludeMedia: false,
		Quiet:        true,
	})
	require.NoError(t, err)

	verifyConn, err := sql.Open("pgx", dsnStr)
	require.NoError(t, err)
	defer verifyConn.Close()
	dumpPath, err := maybeDumpV1V2MigrationResult(t, verifyConn)
	require.NoError(t, err)
	if dumpPath != "" {
		t.Logf("v1->v2 migration dump written: %s", dumpPath)
	}

	// returns the count of the SELECT COUNT(*) FROM query
	queryCount := func(query string, args ...any) int {
		t.Helper()
		var count int
		require.NoError(t, verifyConn.QueryRow(query, args...).Scan(&count))
		return count
	}
	// requires the table name has expected number of rows
	checkTableCountEq := func(table string, expected int) {
		t.Helper()
		got := queryCount(fmt.Sprintf(`SELECT COUNT(*) FROM %s`, table))
		require.Equalf(t, expected, got, "count mismatch for %s", table)
	}
	// requires the query's queryCount has expected number of rows
	checkQueryCountEq := func(query string, expected int, label string) {
		t.Helper()
		got := queryCount(query)
		require.Equalf(t, expected, got, "count mismatch for %s", label)
	}
	// requires the target table has expected number of rows, derived from the
	// sourceCountQuery's queryCount
	checkDerivedCount := func(targetTable, sourceCountQuery string) {
		t.Helper()
		want := queryCount(sourceCountQuery)
		got := queryCount(fmt.Sprintf(`SELECT COUNT(*) FROM %s`, targetTable))
		require.Equalf(t, want, got, "derived count mismatch for %s", targetTable)
	}

	// We always synthesize exactly one default provider during migration.
	checkTableCountEq("providers", 1)
	// Default provider synthesis should produce one credential row per provider.
	checkDerivedCount("provider_credentials", `SELECT COUNT(*) FROM providers`)
	// Models should equal llms_v1 plus one sentinel when any valid experiment has a missing llm_id.
	checkDerivedCount("models", `
		WITH missing_llm_experiment AS (
			SELECT 1
			FROM experiments_v1 e
			INNER JOIN tasks_v1 t ON t.id = e.task_id
			INNER JOIN agents_v1 a ON a.id = t.agent_id
			LEFT JOIN llms_v1 l ON l.id = e.llm_id
			WHERE l.id IS NULL
			LIMIT 1
		)
		SELECT
			(SELECT COUNT(*) FROM llms_v1) +
			CASE WHEN EXISTS(SELECT 1 FROM missing_llm_experiment) THEN 1 ELSE 0 END
	`)
	// Generations should remain one row per v1 generation, even when experiment parents are missing.
	checkDerivedCount("generations", `SELECT COUNT(*) FROM generations_v1`)
	// Usage rows should equal distinct usage IDs attached to translated tasks and experiments.
	checkDerivedCount("usage", `
		SELECT COUNT(*)
		FROM (
			SELECT usage_id AS id FROM tasks WHERE usage_id IS NOT NULL
			UNION
			SELECT usage_id AS id FROM experiments WHERE usage_id IS NOT NULL
		) ids
	`)
	// Golden examples are backfilled from experiment_run_tasks_v1 links, not testcase expected/output columns.
	checkQueryCountEq(
		`SELECT COUNT(*) FROM test_cases WHERE golden_example IS NOT NULL`,
		// This queryCount keeps only testcase rows that have:
		//   1) a run_task row for that testcase,
		//   2) a non-null generation_id pointing at an existing generation, and
		//   3) a valid run->experiment->task->agent parent chain that survives translation.
		// The translated count of test_cases.golden_example must match this derived source count exactly.
		queryCount(`
			SELECT COUNT(*)
			FROM testcases_v1 tc
			WHERE EXISTS (
				SELECT 1
				FROM experiment_run_tasks_v1 rt
				INNER JOIN experiment_runs_v1 r ON r.id = rt.run_id
				INNER JOIN experiments_v1 e ON e.id = r.experiment_id
				INNER JOIN tasks_v1 t ON t.id = e.task_id
				INNER JOIN agents_v1 a ON a.id = t.agent_id
				INNER JOIN generations_v1 g ON g.id = rt.generation_id
				WHERE rt.testcase_id = tc.id
					AND rt.generation_id IS NOT NULL
			)
		`),
		"test_cases.golden_example exact",
	)
	// Feedback scores are a JSON object map (metric_id -> numeric score) on each feedback row.
	// CROSS JOIN LATERAL jsonb_each_text(f.scores) expands each map entry into one row so we can
	// count the exact number of metric-score pairs expected to fan out into v2 scores rows.
	// We filter out NaN/Inf to mirror translator behavior that skips invalid numeric score values.
	checkDerivedCount("scores", `
		SELECT COUNT(*)
		FROM feedback_v1 f
		INNER JOIN users_v1 u ON u.id = f.user_id
		INNER JOIN generations_v1 g ON g.id = f.generation_id
		CROSS JOIN LATERAL jsonb_each_text(f.scores) AS kv(metric_id, score)
		WHERE kv.score::double precision = kv.score::double precision
			AND kv.score::double precision NOT IN ('Infinity'::float8, '-Infinity'::float8)
	`)

	// Users are direct row-for-row translations.
	checkTableCountEq("users", v1BaselineCounts["users_v1"])
	// Agents are direct row-for-row translations.
	checkTableCountEq("agents", v1BaselineCounts["agents_v1"])
	// Tasks should match the valid-parent derived count.
	//
	// NOTE: "valid-parent derived" means the count is derived from only those
	// rows that have valid parent rows in the source table, so in this example,
	// the count is derived from only those tasks_v1 rows that have a valid
	// agent_id in the agents_v1 table, which is then compared to the tasks
	// table's count with an equality comparison.
	checkDerivedCount("tasks", `
		SELECT COUNT(*) FROM tasks_v1 t
		INNER JOIN agents_v1 a ON a.id = t.agent_id
	`)
	// Metrics should match the valid-parent derived count.
	checkDerivedCount("metrics", `
		SELECT COUNT(*) FROM metrics_v1 m
		INNER JOIN tasks_v1 t ON t.id = m.task_id
		INNER JOIN agents_v1 a ON a.id = t.agent_id
	`)
	// Reviews should match the valid-parent derived count.
	checkDerivedCount("reviews", `
		SELECT COUNT(*) FROM reviews_v1 r
		INNER JOIN experiments_v1 e ON e.id = r.experiment_id
		INNER JOIN tasks_v1 t ON t.id = e.task_id
		INNER JOIN agents_v1 a ON a.id = t.agent_id
		INNER JOIN users_v1 u ON u.id = r.user_id
	`)
	// Integrations are direct row-for-row translations.
	checkTableCountEq("integrations", v1BaselineCounts["integrations_v1"])
	// MCP prompts are direct row-for-row translations.
	checkTableCountEq("mcp_prompts", v1BaselineCounts["mcp_prompts_v1"])
	// MCP resources are direct row-for-row translations.
	checkTableCountEq("mcp_resources", v1BaselineCounts["mcp_resources_v1"])
	// MCP tools are direct row-for-row translations.
	checkTableCountEq("mcp_tools", v1BaselineCounts["mcp_tools_v1"])
	// Comments are direct row-for-row translations.
	checkTableCountEq("comments", v1BaselineCounts["comments_v1"])
	// Media rows are direct row-for-row translations.
	checkTableCountEq("media", v1BaselineCounts["media_v1"])
	// Notifications are direct row-for-row translations.
	checkTableCountEq("notifications", v1BaselineCounts["notifications_v1"])
	// Coffer keys are direct row-for-row translations.
	checkTableCountEq("coffer_keys", v1BaselineCounts["coffer_keys_v1"])
	// Coffer secrets include migrated rows plus synthetic credential secrets.
	checkQueryCountEq(
		`SELECT COUNT(*) FROM coffer_secrets`,
		v1BaselineCounts["coffer_secrets_v1"]+queryCount(`SELECT COUNT(*) FROM provider_credentials`),
		"coffer_secrets",
	)

	// Experiments should match the valid-parent derived count.
	checkDerivedCount("experiments", `
		SELECT COUNT(*) FROM experiments_v1 e
		INNER JOIN tasks_v1 t ON t.id = e.task_id
		INNER JOIN agents_v1 a ON a.id = t.agent_id
	`)
	// Task-testcase links should exist only when task parents survive translation.
	checkDerivedCount("task_test_cases", `
		SELECT COUNT(*) FROM testcases_v1 tc
		INNER JOIN tasks_v1 t ON t.id = tc.task_id
		INNER JOIN agents_v1 a ON a.id = t.agent_id
	`)
	// BAOs can split into two rows, so expected count is computed from owner validity.
	checkDerivedCount("business_aligned_objectives", `
		WITH valid_tasks AS (
			SELECT t.id FROM tasks_v1 t
			INNER JOIN agents_v1 a ON a.id = t.agent_id
		)
		SELECT COALESCE(SUM(
			CASE
				WHEN b.agent_id IS NOT NULL AND a.id IS NOT NULL AND b.task_id IS NOT NULL AND vt.id IS NOT NULL THEN 2
				WHEN b.agent_id IS NOT NULL AND a.id IS NOT NULL THEN 1
				WHEN b.task_id IS NOT NULL AND vt.id IS NOT NULL THEN 1
				ELSE 0
			END
		), 0)
		FROM business_aligned_objectives_v1 b
		LEFT JOIN agents_v1 a ON a.id = b.agent_id
		LEFT JOIN valid_tasks vt ON vt.id = b.task_id
	`)

	// requires the target table has all IDs from the sourceIDQuery
	checkNoMissingIDs := func(targetTable, sourceIDQuery string) {
		t.Helper()
		missing := queryCount(fmt.Sprintf(`
			SELECT COUNT(*)
			FROM (%s) src
			LEFT JOIN %s dst ON uuid_send(dst.id) = src.id
			WHERE dst.id IS NULL
		`, sourceIDQuery, targetTable))
		require.Equalf(t, 0, missing, "missing translated IDs for %s", targetTable)
	}

	// User IDs should be preserved across translation.
	checkNoMissingIDs("users", `SELECT id FROM users_v1`)
	// Agent IDs should be preserved across translation.
	checkNoMissingIDs("agents", `SELECT id FROM agents_v1`)
	// Task IDs should be preserved when required agent parents exist.
	checkNoMissingIDs("tasks", `
		SELECT t.id
		FROM tasks_v1 t
		INNER JOIN agents_v1 a ON a.id = t.agent_id
	`)
	// Metric IDs should be preserved when task and agent parents exist.
	checkNoMissingIDs("metrics", `
		SELECT m.id
		FROM metrics_v1 m
		INNER JOIN tasks_v1 t ON t.id = m.task_id
		INNER JOIN agents_v1 a ON a.id = t.agent_id
	`)
	// Experiment IDs should be preserved when task and agent parents exist.
	checkNoMissingIDs("experiments", `
		SELECT e.id
		FROM experiments_v1 e
		INNER JOIN tasks_v1 t ON t.id = e.task_id
		INNER JOIN agents_v1 a ON a.id = t.agent_id
	`)
	// Review IDs should be preserved when required parent chains exist.
	checkNoMissingIDs("reviews", `
		SELECT r.id
		FROM reviews_v1 r
		INNER JOIN experiments_v1 e ON e.id = r.experiment_id
		INNER JOIN tasks_v1 t ON t.id = e.task_id
		INNER JOIN agents_v1 a ON a.id = t.agent_id
		INNER JOIN users_v1 u ON u.id = r.user_id
	`)
	// Test case IDs are retained in v2 test_cases.
	checkNoMissingIDs("test_cases", `SELECT id FROM testcases_v1`)
	// Generation IDs are retained even when experiment links are orphaned.
	checkNoMissingIDs("generations", `SELECT id FROM generations_v1`)
	// Integration IDs should be preserved across translation.
	checkNoMissingIDs("integrations", `SELECT id FROM integrations_v1`)
	// MCP prompt IDs should be preserved across translation.
	checkNoMissingIDs("mcp_prompts", `SELECT id FROM mcp_prompts_v1`)
	// MCP resource IDs should be preserved across translation.
	checkNoMissingIDs("mcp_resources", `SELECT id FROM mcp_resources_v1`)
	// MCP tool IDs should be preserved across translation.
	checkNoMissingIDs("mcp_tools", `SELECT id FROM mcp_tools_v1`)
	// Comment IDs should be preserved across translation.
	checkNoMissingIDs("comments", `SELECT id FROM comments_v1`)
	// Media IDs should be preserved across translation.
	checkNoMissingIDs("media", `SELECT id FROM media_v1`)
	// Notification IDs should be preserved across translation.
	checkNoMissingIDs("notifications", `SELECT id FROM notifications_v1`)
	// Original coffer secret IDs should still exist after migration.
	checkNoMissingIDs("coffer_secrets", `SELECT id FROM coffer_secrets_v1`)

	// requires the childTable has no foreign key references to missing parent rows
	checkNoDanglingFK := func(childTable, fkColumn, parentTable, parentColumn, label string) {
		t.Helper()
		dangling := queryCount(fmt.Sprintf(`
			SELECT COUNT(*)
			FROM %s child
			LEFT JOIN %s parent ON child.%s = parent.%s
			WHERE child.%s IS NOT NULL AND parent.%s IS NULL
		`, childTable, parentTable, fkColumn, parentColumn, fkColumn, parentColumn))
		require.Equalf(t, 0, dangling, "dangling FK for %s", label)
	}

	// Required task owners should always resolve to an existing agent.
	checkNoDanglingFK("tasks", "agent_id", "agents", "id", "tasks.agent_id")
	// Required metric owners should always resolve to an existing task.
	checkNoDanglingFK("metrics", "task_id", "tasks", "id", "metrics.task_id")
	// Required experiment owners should always resolve to an existing task.
	checkNoDanglingFK("experiments", "task_id", "tasks", "id", "experiments.task_id")
	// Required experiment model links should always resolve to an existing model.
	checkNoDanglingFK("experiments", "model_id", "models", "id", "experiments.model_id")
	// Reviews should only reference existing experiments.
	checkNoDanglingFK("reviews", "experiment_id", "experiments", "id", "reviews.experiment_id")
	// Reviews should only reference existing users.
	checkNoDanglingFK("reviews", "user_id", "users", "id", "reviews.user_id")
	// Provider credentials should only reference existing providers.
	checkNoDanglingFK("provider_credentials", "provider_id", "providers", "id", "provider_credentials.provider_id")
	// Provider credentials should only reference existing coffer secrets.
	checkNoDanglingFK("provider_credentials", "secret_id", "coffer_secrets", "id", "provider_credentials.secret_id")
	// Task-testcase links should only reference existing tasks.
	checkNoDanglingFK("task_test_cases", "task_id", "tasks", "id", "task_test_cases.task_id")
	// Task-testcase links should only reference existing test cases.
	checkNoDanglingFK("task_test_cases", "test_case_id", "test_cases", "id", "task_test_cases.test_case_id")
	// MCP rows should only reference existing integrations.
	checkNoDanglingFK("mcp_prompts", "integration_id", "integrations", "id", "mcp_prompts.integration_id")
	checkNoDanglingFK("mcp_resources", "integration_id", "integrations", "id", "mcp_resources.integration_id")
	checkNoDanglingFK("mcp_tools", "integration_id", "integrations", "id", "mcp_tools.integration_id")
	// Scores should only reference existing users, generations, metrics, and optional reviews.
	checkNoDanglingFK("scores", "reviewer_id", "users", "id", "scores.reviewer_id")
	checkNoDanglingFK("scores", "generation_id", "generations", "id", "scores.generation_id")
	checkNoDanglingFK("scores", "metric_id", "metrics", "id", "scores.metric_id")
	checkNoDanglingFK("scores", "review_id", "reviews", "id", "scores.review_id")
	// Self-reference links should resolve within comments/media after two-pass fixups.
	checkNoDanglingFK("comments", "reply_to", "comments", "id", "comments.reply_to")
	checkNoDanglingFK("media", "converted_from", "media", "id", "media.converted_from")

	// BAOs must satisfy the exactly-one-owner invariant in v2
	checkQueryCountEq(`
		SELECT COUNT(*)
		FROM business_aligned_objectives
		WHERE ((agent_id IS NOT NULL)::int + (task_id IS NOT NULL)::int + (workflow_id IS NOT NULL)::int) <> 1
	`, 0, "bao exactly-one-owner")
}

//===========================================================================
// Helper Functions
//===========================================================================

var v1v2DumpTables = []string{
	"usage",
	"providers",
	"provider_credentials",
	"model_licenses",
	"models",
	"schemas",
	"agents",
	"business_aligned_objectives",
	"tasks",
	"metrics",
	"test_cases",
	"test_case_versions",
	"task_test_cases",
	"experiments",
	"experiment_prompts",
	"experiment_resources",
	"experiment_tools",
	"experiment_test_cases",
	"generations",
	"generation_media",
	"scores",
	"reviews",
	"integrations",
	"mcp_prompts",
	"mcp_resources",
	"mcp_tools",
	"comments",
	"media",
	"notifications",
	"coffer_keys",
	"coffer_secrets",
}

// maybeDumpV1V2MigrationResult writes a per-table JSON snapshot of translated
// v2 rows when ENDEAVOR_E2E_DUMP_V1V2 is set.
func maybeDumpV1V2MigrationResult(t *testing.T, db *sql.DB) (string, error) {
	t.Helper()
	if strings.TrimSpace(os.Getenv(e2eV1V2DumpEnvVar)) == "" {
		return "", nil
	}

	repoRoot, err := e2eRepoRoot()
	if err != nil {
		return "", err
	}
	dumpDir := filepath.Join(repoRoot, "tmp", "v1v2dump")
	if err := os.MkdirAll(dumpDir, 0o755); err != nil {
		return "", err
	}

	safeTestName := strings.NewReplacer("/", "_", "\\", "_", " ", "_").Replace(t.Name())
	dumpPath := filepath.Join(dumpDir, fmt.Sprintf("%s_%d.json", safeTestName, time.Now().UnixNano()))

	payload := make(map[string][]json.RawMessage, len(v1v2DumpTables))
	for _, table := range v1v2DumpTables {
		rows, err := dumpTableJSONRows(db, table)
		if err != nil {
			return "", fmt.Errorf("dump %s: %w", table, err)
		}
		payload[table] = rows
	}

	blob, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(dumpPath, blob, 0o644); err != nil {
		return "", err
	}
	return dumpPath, nil
}

func dumpTableJSONRows(db *sql.DB, table string) ([]json.RawMessage, error) {
	query := fmt.Sprintf(`SELECT to_jsonb(t) FROM %s AS t ORDER BY to_jsonb(t)::text`, table)
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]json.RawMessage, 0, 32)
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		out = append(out, append(json.RawMessage(nil), raw...))
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func e2eRepoRoot() (string, error) {
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("e2e: runtime.Caller failed")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", "..")), nil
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
