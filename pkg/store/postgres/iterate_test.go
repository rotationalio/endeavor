package postgres_test

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"

	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
)

// ============================================================
// Integration tests
// ============================================================

// TestIterateLoad_usersRoundTrip walks the users table inside a repeatable-read snapshot tx to
// ensure Iterate scans without error (row count may be zero on an empty database).
func TestIterateLoad_usersRoundTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test")
	}
	conftest.LoadEnv(t)
	st, storeURL := conftest.OpenTestDB(t, "iterate_users", conftest.TestDBOptions{})
	conftest.InstallConfig(t, storeURL)

	ctx := context.Background()
	pg := st

	tx, err := pg.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	require.NoError(t, err)
	defer tx.Rollback()

	var seen int
	err = tx.Iterate(ctx, "users_v1", func(m models.Model) error {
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
	conftest.LoadEnv(t)
	st, _ := conftest.OpenTestDB(t, "iterate_roundtrip", conftest.TestDBOptions{})

	ctx := context.Background()
	pg := st

	tx, err := pg.BeginTx(ctx, &sql.TxOptions{ReadOnly: false, Isolation: sql.LevelReadCommitted})
	require.NoError(t, err)
	defer tx.Rollback()

	_, err = tx.Exec("SET CONSTRAINTS ALL DEFERRED")
	require.NoError(t, err)

	parts := make([]string, 0, len(models.Registry()))
	for _, e := range models.Registry() {
		parts = append(parts, pgx.Identifier{e.Table}.Sanitize())
	}
	_, err = tx.Exec("TRUNCATE TABLE " + strings.Join(parts, ", ") + " CASCADE")
	require.NoError(t, err)

	uid := iterateTestULID(0x01)
	ts := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	u := &models.User{BaseModel: models.BaseModel{ID: uid, Created: ts, Modified: ts}, Name: "itest", Email: "itest-iterate@example.com"}
	require.NoError(t, tx.Load(ctx, "users_v1", txn.ModeRequireEmpty, u))

	agentID := iterateTestULID(0x02)
	ag := &models.Agent{BaseModel: models.BaseModel{ID: agentID, Created: ts, Modified: ts}, Name: "a", Slug: "itest-slug-iterate", Description: "d"}
	require.NoError(t, tx.Load(ctx, "agents_v1", txn.ModeRequireEmpty, ag))

	taskID := iterateTestULID(0x03)
	tk := &models.Task{
		BaseModel: models.BaseModel{ID: taskID, Created: ts, Modified: ts},
		AgentID:   agentID, Name: "t", Slug: "itest-task-iterate", Description: "",
		State: enum.TaskStateDraft, InputType: "text/plain", OutputType: "application/json",
	}
	require.NoError(t, tx.Load(ctx, "tasks_v1", txn.ModeRequireEmpty, tk))

	llmID := iterateTestULID(0x04)
	llm := &models.LLM{
		BaseModel: models.BaseModel{ID: llmID, Created: ts, Modified: ts},
		Name:      "L", Slug: "itest-llm-iterate", Description: "", Endpoint: "https://x",
	}
	require.NoError(t, tx.Load(ctx, "llms_v1", txn.ModeRequireEmpty, llm))

	metricID := iterateTestULID(0x05)
	met := &models.Metric{
		BaseModel: models.BaseModel{ID: metricID, Created: ts, Modified: ts},
		TaskID:    taskID,
		Criterion: models.Criterion{
			Name: "m", Description: "", Type: enum.MetricTypeBoolean, Widget: enum.WidgetUnknown,
			Options: models.Options{{Label: "alpha", Value: 1}, {Label: "beta", Value: 2}},
		},
	}
	require.NoError(t, tx.Load(ctx, "metrics_v1", txn.ModeRequireEmpty, met))

	payload := []byte("blob-bytes")
	sum := sha256.Sum256(payload)
	mediaID := iterateTestULID(0x06)
	med := &models.Media{
		BaseModel: models.BaseModel{ID: mediaID, Created: ts, Modified: ts},
		Name:      "f.bin", URI: "file:///tmp/x", ContentType: "application/octet-stream",
		FileSize: int64(len(payload)), Checksum: sum[:], CreatedBy: ulid.NullULID{ULID: uid, Valid: true},
	}
	require.NoError(t, tx.Load(ctx, "media_v1", txn.ModeRequireEmpty, med))

	expID := iterateTestULID(0x07)
	ex := &models.Experiment{
		BaseModel: models.BaseModel{ID: expID, Created: ts, Modified: ts},
		Name:      "e", Slug: "itest-exp-iterate", Status: enum.ExperimentStatusDraft, TaskID: taskID, LLMID: llmID,
	}
	require.NoError(t, tx.Load(ctx, "experiments_v1", txn.ModeRequireEmpty, ex))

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
	require.NoError(t, tx.Load(ctx, "experiment_runs_v1", txn.ModeRequireEmpty, run))

	tcID := iterateTestULID(0x09)
	tc := &models.TestCase{
		BaseModel: models.BaseModel{ID: tcID, Created: ts, Modified: ts},
		TaskID:    taskID, Name: "c", InputType: "text/plain", OutputType: "application/json",
	}
	require.NoError(t, tx.Load(ctx, "testcases_v1", txn.ModeRequireEmpty, tc))

	genID := iterateTestULID(0x0a)
	gen := &models.Generation{
		BaseModel: models.BaseModel{ID: genID, Created: ts, Modified: ts},
		TaskID:    taskID, ExperimentID: expID, Name: "g", LLMSlug: "itest-llm-iterate",
		OutputType: "application/json",
	}
	require.NoError(t, tx.Load(ctx, "generations_v1", txn.ModeRequireEmpty, gen))

	rt := &models.RunTask{
		RunID: runID, TestCaseID: tcID, GenerationID: ulid.NullULID{ULID: genID, Valid: true},
		Status: enum.TaskStatusCompleted, Error: sql.NullString{}, Created: ts, Modified: ts,
	}
	require.NoError(t, tx.Load(ctx, "experiment_run_tasks_v1", txn.ModeRequireEmpty, rt))
	require.NoError(t, tx.Load(ctx, "experiment_run_tasks_v1", txn.ModeUpsert, rt))

	var gotMetric int
	err = tx.Iterate(ctx, "metrics_v1", func(m models.Model) error {
		mm := m.(*models.Metric)
		if mm.ID == metricID {
			gotMetric++
			require.Len(t, mm.Criterion.Options, 2)
		}
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, 1, gotMetric)

	var gotMedia int
	err = tx.Iterate(ctx, "media_v1", func(m models.Model) error {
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

// iterateTestULID returns a fixed distinct id for integration seed data.
func iterateTestULID(suffix byte) ulid.ULID {
	return ulid.ULID([16]byte{0x01, 0xe2, 0xe0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0xaa, suffix})
}
