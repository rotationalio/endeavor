package postgres_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
	"go.rtnl.ai/endeavor/pkg/store/txn"
)

// ============================================================
// Integration tests (ENDEAVOR_DATABASE_URL; skipped with -short)
// ============================================================

// TestIterateLoad_usersRoundTrip walks the users table inside a repeatable-read snapshot tx to
// ensure Iterate scans without error (row count may be zero on an empty database).
func TestIterateLoad_usersRoundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	LoadEnv(t)
	dsn := os.Getenv("ENDEAVOR_DATABASE_URL")
	if dsn == "" {
		t.Skip("ENDEAVOR_DATABASE_URL not set")
	}

	// Setup: read-only RR tx matches backup snapshot isolation.
	ctx := context.Background()
	st, err := store.Open(dsn)
	require.NoError(t, err)
	defer st.Close()

	pg, ok := st.(*postgres.Store)
	require.True(t, ok)

	tx, err := pg.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	require.NoError(t, err)
	defer tx.Rollback()

	// Act: walk users; callback must run without scan errors (empty DBs yield zero rows).
	var seen int
	err = tx.Iterate(ctx, "users", func(m models.Model) error {
		seen++
		_ = m.(*models.User)
		return nil
	})
	require.NoError(t, err)

	require.GreaterOrEqual(t, seen, 0)
}

// TestIterateLoad_roundTripInTransaction seeds FK-ordered rows inside a rolled-back transaction
// (truncate + deferred constraints), including JSONB options, BYTEA checksums, and a second
// experiment_run_tasks upsert, then asserts Iterate returns matching values.
func TestIterateLoad_roundTripInTransaction(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	LoadEnv(t)
	dsn := os.Getenv("ENDEAVOR_DATABASE_URL")
	if dsn == "" {
		t.Skip("ENDEAVOR_DATABASE_URL not set")
	}

	ctx := context.Background()
	st, err := store.Open(dsn)
	require.NoError(t, err)
	defer st.Close()

	pg, ok := st.(*postgres.Store)
	require.True(t, ok)

	tx, err := pg.BeginTx(ctx, &sql.TxOptions{ReadOnly: false, Isolation: sql.LevelReadCommitted})
	require.NoError(t, err)
	defer tx.Rollback()

	// Deferred FK checks and empty tables (same prelude as restore truncate-replace).
	_, err = tx.Exec("SET CONSTRAINTS ALL DEFERRED")
	require.NoError(t, err)

	parts := make([]string, 0, len(models.Registry()))
	for _, e := range models.Registry() {
		parts = append(parts, pq.QuoteIdentifier(e.Table))
	}
	_, err = tx.Exec("TRUNCATE TABLE " + strings.Join(parts, ", ") + " CASCADE")
	require.NoError(t, err)

	// Fixed ULIDs keep inserts and any JSON round-trips deterministic.
	uid := iterateTestULID(0x01)
	ts := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	u := &models.User{BaseModel: models.BaseModel{ID: uid, Created: ts, Modified: ts}, Name: "itest", Email: "itest-iterate@example.com"}
	require.NoError(t, tx.Load(ctx, "users", txn.ModeRequireEmpty, u))

	agentID := iterateTestULID(0x02)
	ag := &models.Agent{BaseModel: models.BaseModel{ID: agentID, Created: ts, Modified: ts}, Name: "a", Slug: "itest-slug-iterate", Description: "d"}
	require.NoError(t, tx.Load(ctx, "agents", txn.ModeRequireEmpty, ag))

	taskID := iterateTestULID(0x03)
	tk := &models.Task{
		BaseModel: models.BaseModel{ID: taskID, Created: ts, Modified: ts},
		AgentID:   agentID, Name: "t", Slug: "itest-task-iterate", Description: "",
		State: enum.TaskStateDraft, InputType: "text/plain", OutputType: "application/json",
	}
	require.NoError(t, tx.Load(ctx, "tasks", txn.ModeRequireEmpty, tk))

	llmID := iterateTestULID(0x04)
	llm := &models.LLM{
		BaseModel: models.BaseModel{ID: llmID, Created: ts, Modified: ts},
		Name:      "L", Slug: "itest-llm-iterate", Description: "", Endpoint: "https://x",
	}
	require.NoError(t, tx.Load(ctx, "llms", txn.ModeRequireEmpty, llm))

	metricID := iterateTestULID(0x05)
	met := &models.Metric{
		BaseModel: models.BaseModel{ID: metricID, Created: ts, Modified: ts},
		TaskID:    taskID,
		Criterion: models.Criterion{
			Name: "m", Description: "", Type: enum.MetricTypeBoolean, Widget: enum.WidgetUnknown,
			Options: models.Options{{Label: "alpha", Value: 1}, {Label: "beta", Value: 2}},
		},
	}
	require.NoError(t, tx.Load(ctx, "metrics", txn.ModeRequireEmpty, met))

	payload := []byte("blob-bytes")
	sum := sha256.Sum256(payload)
	mediaID := iterateTestULID(0x06)
	med := &models.Media{
		BaseModel: models.BaseModel{ID: mediaID, Created: ts, Modified: ts},
		Name:      "f.bin", URI: "file:///tmp/x", ContentType: "application/octet-stream",
		FileSize: int64(len(payload)), Checksum: sum[:], CreatedBy: ulid.NullULID{ULID: uid, Valid: true},
	}
	require.NoError(t, tx.Load(ctx, "media", txn.ModeRequireEmpty, med))

	expID := iterateTestULID(0x07)
	ex := &models.Experiment{
		BaseModel: models.BaseModel{ID: expID, Created: ts, Modified: ts},
		Name:      "e", Slug: "itest-exp-iterate", Status: enum.ExperimentStatusDraft, TaskID: taskID, LLMID: llmID,
	}
	require.NoError(t, tx.Load(ctx, "experiments", txn.ModeRequireEmpty, ex))

	runID := iterateTestULID(0x08)
	run := &models.Run{
		BaseModel:        models.BaseModel{ID: runID, Created: ts, Modified: ts},
		ExperimentID:     expID,
		Status:           enum.TaskStatusCompleted,
		InputTokens:      0,
		OutputTokens:     0,
		TotalCost:        0,
		EnergyCost:       0,
		InferenceLatency: 0,
		Completed:        0,
		Failed:           0,
		Canceled:         0,
	}
	require.NoError(t, tx.Load(ctx, "experiment_runs", txn.ModeRequireEmpty, run))

	tcID := iterateTestULID(0x09)
	tc := &models.TestCase{
		BaseModel: models.BaseModel{ID: tcID, Created: ts, Modified: ts},
		TaskID:    taskID, Name: "c", InputType: "text/plain", OutputType: "application/json",
	}
	require.NoError(t, tx.Load(ctx, "testcases", txn.ModeRequireEmpty, tc))

	genID := iterateTestULID(0x0a)
	gen := &models.Generation{
		BaseModel: models.BaseModel{ID: genID, Created: ts, Modified: ts},
		TaskID:    taskID, ExperimentID: expID, Name: "g", LLMSlug: "itest-llm-iterate",
		OutputType: "application/json",
	}
	require.NoError(t, tx.Load(ctx, "generations", txn.ModeRequireEmpty, gen))

	rt := &models.RunTask{
		RunID: runID, TestCaseID: tcID, GenerationID: ulid.NullULID{ULID: genID, Valid: true},
		Status: enum.TaskStatusCompleted, Error: sql.NullString{}, Created: ts, Modified: ts,
	}
	require.NoError(t, tx.Load(ctx, "experiment_run_tasks", txn.ModeRequireEmpty, rt))
	require.NoError(t, tx.Load(ctx, "experiment_run_tasks", txn.ModeUpsert, rt))

	// Assert: JSONB options on metrics survived Load + Iterate round-trip.
	var gotMetric int
	err = tx.Iterate(ctx, "metrics", func(m models.Model) error {
		mm := m.(*models.Metric)
		if mm.ID == metricID {
			gotMetric++
			require.Len(t, mm.Criterion.Options, 2)
		}
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, 1, gotMetric)

	// Assert: BYTEA checksum on media matches what we inserted.
	var gotMedia int
	err = tx.Iterate(ctx, "media", func(m models.Model) error {
		mm := m.(*models.Media)
		if mm.ID == mediaID {
			gotMedia++
			require.Equal(t, sum[:], []byte(mm.Checksum))
		}
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, 1, gotMedia)
}

//===========================================================================
// Helper Functions
//===========================================================================

// iterateTestULID returns a fixed distinct id for integration seed data. Encoded ULID strings
// must be 26 Crockford base32 characters; longer hex-like strings panic in ulid.MustParse.
func iterateTestULID(suffix byte) ulid.ULID {
	return ulid.ULID([16]byte{0x01, 0xe2, 0xe0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0xaa, suffix})
}
