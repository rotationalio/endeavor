package backup

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	terrors "go.rtnl.ai/endeavor/pkg/errors"
	v1models "go.rtnl.ai/endeavor/pkg/store/models"
	storev2 "go.rtnl.ai/endeavor/pkg/storev2"
	v2models "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

const (
	defaultV1SchemaMin = 1
	defaultV1SchemaMax = 15
)

// RestorerV2 restores a v1 backup archive into the v2 store schema.
type RestorerV2 struct {
	Store  *storev2.Store
	Blobs  blobs.Store
	DryRun bool
	Logger ProgressFn
	// ArchiveSource is optional metadata for ValidateReport.Source.
	ArchiveSource string
	// SupportedV1SchemaMin and SupportedV1SchemaMax define accepted source archive schema versions.
	SupportedV1SchemaMin int
	SupportedV1SchemaMax int
}

// Run validates, decodes, translates, and restores v1 backup rows into v2 tables.
func (r *RestorerV2) Run(ctx context.Context, ra io.ReaderAt, size int64) (report *ValidateReport, err error) {
	ctx, _, end := maybeSpan(ctx, restoreTracer, "restore_v2.run",
		trace.WithAttributes(attribute.Bool(AttrDryRun, r.DryRun)),
	)
	defer func() { end("restore_v2.run done", err) }()

	if r.Store == nil {
		return nil, fmt.Errorf("backup: v2 restore requires a v2 store")
	}

	ctx, _, vEnd := maybeSpan(ctx, restoreTracer, "restore_v2.validate")
	report, err = Validate(ctx, ra, size, r.ArchiveSource)
	vEnd("restore_v2.validate", err)
	if err != nil {
		return report, err
	}
	if !report.OK {
		return report, fmt.Errorf("backup: validate failed: %s", strings.Join(report.Errors, "; "))
	}

	zr, err := zip.NewReader(ra, size)
	if err != nil {
		return report, err
	}

	manifest, err := ReadManifestFromZip(zr)
	if err != nil {
		return report, err
	}
	if manifest.ModelVersion != v1models.Version {
		return report, fmt.Errorf("%w: %q", ErrUnknownModelVersion, manifest.ModelVersion)
	}
	if err = r.assertSupportedSourceSchema(manifest.SchemaVersion); err != nil {
		return report, err
	}
	if manifest.IncludeMedia && r.Blobs == nil {
		return report, fmt.Errorf("backup: Blobs is required when archive include_media is true")
	}

	data, err := decodeV1ArchiveData(zr, manifest, r.Logger)
	if err != nil {
		return report, err
	}

	translator := NewTranslatorV1V2()
	translated, err := translator.Translate(data)
	if err != nil {
		return report, err
	}

	if r.DryRun {
		rlog.InfoAttrs(ctx, "endb v2 restore dry-run complete", slog.Bool(AttrDryRun, true))
		return report, nil
	}

	var createdCredentialSecrets []ulid.ULID
	if err = r.Store.WithTx(ctx, nil, func(tx *storev2.Txn) error {
		if err := assertV2RestoreTargetEmpty(tx); err != nil {
			return err
		}
		created, err := insertTranslatedV2(ctx, tx, r.Store, translated, r.Logger)
		if err != nil {
			return err
		}
		createdCredentialSecrets = append(createdCredentialSecrets, created...)
		if manifest.IncludeMedia && r.Blobs != nil {
			if err := restoreV2MediaBlobs(ctx, tx, zr, r.Blobs); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		if cleanupErr := cleanupCredentialSecrets(ctx, createdCredentialSecrets); cleanupErr != nil {
			rlog.WarnAttrs(ctx, "endb v2 restore credential cleanup failed", slog.Any("err", cleanupErr))
		}
		return report, err
	}

	rlog.InfoAttrs(ctx, "endb v2 restore committed", slog.Bool(AttrValidated, true))
	return report, nil
}

// assertSupportedSourceSchema verifies source archive schema compatibility for v1->v2.
func (r *RestorerV2) assertSupportedSourceSchema(schema int) error {
	minSchema := r.SupportedV1SchemaMin
	maxSchema := r.SupportedV1SchemaMax
	if minSchema <= 0 {
		minSchema = defaultV1SchemaMin
	}
	if maxSchema <= 0 {
		maxSchema = defaultV1SchemaMax
	}
	if schema < minSchema || schema > maxSchema {
		return fmt.Errorf("backup: unsupported v1 source schema_version=%d (supported %d-%d)", schema, minSchema, maxSchema)
	}
	return nil
}

// decodeV1ArchiveData decodes all v1 registry table rows from archive JSONL files.
func decodeV1ArchiveData(zr *zip.Reader, manifest *Manifest, logger ProgressFn) (*V1ArchiveData, error) {
	out := &V1ArchiveData{}
	registry := v1models.Registry()
	total := len(registry)
	for i, entry := range registry {
		if logger != nil {
			logger("restore-v2.decode", entry.Table, i+1, total)
		}
		rows, err := decodeV1TableJSONL(zr, entry.Table, manifest)
		if err != nil {
			return nil, err
		}
		switch entry.Table {
		case "users_v1":
			out.Users, err = castV1Rows[*v1models.User](entry.Table, rows)
		case "llms_v1":
			out.LLMs, err = castV1Rows[*v1models.LLM](entry.Table, rows)
		case "agents_v1":
			out.Agents, err = castV1Rows[*v1models.Agent](entry.Table, rows)
		case "tasks_v1":
			out.Tasks, err = castV1Rows[*v1models.Task](entry.Table, rows)
		case "metrics_v1":
			out.Metrics, err = castV1Rows[*v1models.Metric](entry.Table, rows)
		case "testcases_v1":
			out.TestCases, err = castV1Rows[*v1models.TestCase](entry.Table, rows)
		case "business_aligned_objectives_v1":
			out.BAOs, err = castV1Rows[*v1models.BAO](entry.Table, rows)
		case "experiments_v1":
			out.Experiments, err = castV1Rows[*v1models.Experiment](entry.Table, rows)
		case "experiment_runs_v1":
			out.ExperimentRuns, err = castV1Rows[*v1models.Run](entry.Table, rows)
		case "generations_v1":
			out.Generations, err = castV1Rows[*v1models.Generation](entry.Table, rows)
		case "experiment_run_tasks_v1":
			out.ExperimentRunTasks, err = castV1Rows[*v1models.RunTask](entry.Table, rows)
		case "reviews_v1":
			out.Reviews, err = castV1Rows[*v1models.Review](entry.Table, rows)
		case "feedback_v1":
			out.Feedback, err = castV1Rows[*v1models.Feedback](entry.Table, rows)
		case "integrations_v1":
			out.Integrations, err = castV1Rows[*v1models.Integration](entry.Table, rows)
		case "mcp_prompts_v1":
			out.MCPPrompts, err = castV1Rows[*v1models.MCPPrompt](entry.Table, rows)
		case "mcp_resources_v1":
			out.MCPResources, err = castV1Rows[*v1models.MCPResource](entry.Table, rows)
		case "mcp_tools_v1":
			out.MCPTools, err = castV1Rows[*v1models.MCPTool](entry.Table, rows)
		case "comments_v1":
			out.Comments, err = castV1Rows[*v1models.Comment](entry.Table, rows)
		case "media_v1":
			out.Media, err = castV1Rows[*v1models.Media](entry.Table, rows)
		case "notifications_v1":
			out.Notifications, err = castV1Rows[*v1models.Notification](entry.Table, rows)
		case "coffer_secrets_v1":
			out.CofferSecrets, err = castV1Rows[*v1models.CofferSecret](entry.Table, rows)
		case "coffer_keys_v1":
			out.CofferKeys, err = castV1Rows[*v1models.CofferKey](entry.Table, rows)
		default:
			err = fmt.Errorf("%w: %s", ErrUnknownTable, entry.Table)
		}
		if err != nil {
			return nil, err
		}
	}

	return out, nil
}

// decodeV1TableJSONL decodes one v1 data/<table>.jsonl stream into model values.
func decodeV1TableJSONL(zr *zip.Reader, table string, manifest *Manifest) ([]v1models.Model, error) {
	zf, err := zipDataJSONL(zr, table)
	if err != nil {
		return nil, err
	}
	rc, err := zf.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	entry, ok := v1models.Lookup(table)
	if !ok {
		return nil, ErrUnknownTable
	}

	sc := bufio.NewScanner(rc)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	rows := make([]v1models.Model, 0, 64)
	for sc.Scan() {
		line := sc.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var env jsonlEnvelope
		if err := json.Unmarshal(line, &env); err != nil {
			return nil, err
		}
		if env.Type != table {
			return nil, fmt.Errorf("%w: want %s", ErrUnexpectedRowType, table)
		}
		if env.Version != manifest.ModelVersion {
			return nil, ErrRowVersionMismatch
		}
		row := entry.New()
		if err := json.Unmarshal(env.Model, row); err != nil {
			return nil, err
		}
		rows = append(rows, row)
	}
	return rows, sc.Err()
}

// castV1Rows casts decoded models into strongly-typed slices.
func castV1Rows[T any](table string, rows []v1models.Model) ([]T, error) {
	out := make([]T, 0, len(rows))
	for _, row := range rows {
		typed, ok := row.(T)
		if !ok {
			return nil, fmt.Errorf("backup: typed cast failed for table %s", table)
		}
		out = append(out, typed)
	}
	return out, nil
}

// assertV2RestoreTargetEmpty ensures the target v2 tables are empty before restore.
func assertV2RestoreTargetEmpty(tx *storev2.Txn) error {
	for _, table := range v2RestoreGuardTables {
		var n int
		q := fmt.Sprintf("SELECT COUNT(*) FROM %s", table)
		if err := tx.QueryRow(q).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return fmt.Errorf("%w: table %s has %d rows", terrors.ErrTargetNotEmpty, table, n)
		}
	}
	return nil
}

var v2RestoreGuardTables = []string{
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

// insertTranslatedV2 inserts translated rows in FK-safe order in a single tx.
func insertTranslatedV2(ctx context.Context, tx *storev2.Txn, store *storev2.Store, rows *V2TranslatedData, logger ProgressFn) ([]ulid.ULID, error) {
	createdCredentialSecrets, err := materializeProviderCredentialSecrets(ctx, store, rows)
	if err != nil {
		return createdCredentialSecrets, err
	}

	steps := []struct {
		table string
		run   func() error
	}{
		{
			table: "providers",
			run: func() error {
				for _, row := range rows.Providers {
					if _, err := tx.InsertProvider(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "model_licenses",
			run: func() error {
				for _, row := range rows.Licenses {
					if _, err := tx.InsertLicense(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "models",
			run: func() error {
				for _, row := range rows.Models {
					if _, err := tx.InsertModel(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "usage",
			run: func() error {
				for _, row := range rows.Usages {
					if _, err := tx.InsertUsage(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "users",
			run: func() error {
				for _, row := range rows.Users {
					if _, err := tx.InsertUser(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "coffer_keys",
			run: func() error {
				for _, row := range rows.CofferKeys {
					if _, err := tx.InsertCofferKey(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "coffer_secrets",
			run: func() error {
				for _, row := range rows.CofferSecrets {
					if _, err := tx.InsertCofferSecret(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "provider_credentials",
			run: func() error {
				for _, row := range rows.ProviderCredentials {
					if _, err := tx.InsertProviderCredential(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "integrations",
			run: func() error {
				for _, row := range rows.Integrations {
					if _, err := tx.InsertIntegration(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "schemas",
			run: func() error {
				for _, row := range rows.Schemas {
					if _, err := tx.InsertSchema(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "mcp_prompts",
			run: func() error {
				for _, row := range rows.MCPPrompts {
					if _, err := tx.InsertMCPPrompt(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "mcp_resources",
			run: func() error {
				for _, row := range rows.MCPResources {
					if _, err := tx.InsertMCPResource(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "mcp_tools",
			run: func() error {
				for _, row := range rows.MCPTools {
					if _, err := tx.InsertMCPTool(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "agents",
			run: func() error {
				for _, row := range rows.Agents {
					copyRow := *row
					copyRow.BAOID = ulid.NullULID{}
					if _, err := tx.InsertAgent(&copyRow); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "tasks",
			run: func() error {
				for _, row := range rows.Tasks {
					copyRow := *row
					copyRow.BAOID = ulid.NullULID{}
					if _, err := tx.InsertTask(&copyRow); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "metrics",
			run: func() error {
				for _, row := range rows.Metrics {
					if _, err := tx.InsertMetric(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "business_aligned_objectives",
			run: func() error {
				for _, row := range rows.BAOs {
					if _, err := tx.InsertBAO(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "agents_tasks_patch",
			run: func() error {
				return patchAgentTaskBAORefs(tx, rows.BAOs)
			},
		},
		{
			table: "experiments",
			run: func() error {
				for _, row := range rows.Experiments {
					if _, err := tx.InsertExperiment(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "generations",
			run: func() error {
				for _, row := range rows.Generations {
					if _, err := tx.InsertGeneration(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "generation_media",
			run: func() error {
				for _, row := range rows.GenerationMedia {
					if _, err := tx.InsertGenerationMedia(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "test_cases",
			run: func() error {
				for _, row := range rows.TestCases {
					if _, err := tx.InsertTestCase(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "test_case_versions",
			run: func() error {
				for _, row := range rows.TestCaseVersions {
					if _, err := tx.InsertTestCaseVersion(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "task_test_cases",
			run: func() error {
				for _, row := range rows.TaskTestCases {
					if _, err := tx.InsertTaskTestCase(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "experiment_prompts",
			run: func() error {
				for _, row := range rows.ExperimentPrompts {
					if _, err := tx.InsertExperimentPrompt(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "experiment_resources",
			run: func() error {
				for _, row := range rows.ExperimentResources {
					if _, err := tx.InsertExperimentResource(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "experiment_tools",
			run: func() error {
				for _, row := range rows.ExperimentTools {
					if _, err := tx.InsertExperimentTool(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "experiment_test_cases",
			run: func() error {
				for _, row := range rows.ExperimentTestCases {
					if _, err := tx.InsertExperimentTestCase(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "reviews",
			run: func() error {
				for _, row := range rows.Reviews {
					if _, err := tx.InsertReview(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "scores",
			run: func() error {
				for _, row := range rows.Scores {
					if _, err := tx.InsertScore(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
		{
			table: "media",
			run: func() error {
				return insertMediaInDependencyOrder(tx, rows.Media)
			},
		},
		{
			table: "comments",
			run: func() error {
				return insertCommentsInDependencyOrder(tx, rows.Comments)
			},
		},
		{
			table: "notifications",
			run: func() error {
				for _, row := range rows.Notifications {
					if _, err := tx.InsertNotification(row); err != nil {
						return err
					}
				}
				return nil
			},
		},
	}

	for i, step := range steps {
		if logger != nil {
			logger("restore-v2.insert", step.table, i+1, len(steps))
		}
		if err := step.run(); err != nil {
			return createdCredentialSecrets, fmt.Errorf("insert %s: %w", step.table, err)
		}
	}
	return createdCredentialSecrets, nil
}

// patchAgentTaskBAORefs performs the second phase of BAO cycle handling by writing
// back bao_id to agents/tasks after BAO rows are inserted.
func patchAgentTaskBAORefs(tx *storev2.Txn, baRows []*v2models.BAO) error {
	for _, row := range baRows {
		if row.AgentID.Valid && !row.AgentID.ULID.IsZero() {
			if _, err := tx.Exec(
				`UPDATE agents SET bao_id = :bao_id WHERE id = :agent_id`,
				sql.Named("bao_id", row.ID),
				sql.Named("agent_id", row.AgentID.ULID),
			); err != nil {
				return err
			}
		}
		if row.TaskID.Valid && !row.TaskID.ULID.IsZero() {
			if _, err := tx.Exec(
				`UPDATE tasks SET bao_id = :bao_id WHERE id = :task_id`,
				sql.Named("bao_id", row.ID),
				sql.Named("task_id", row.TaskID.ULID),
			); err != nil {
				return err
			}
		}
	}
	return nil
}

// materializeProviderCredentialSecrets persists translated credential payloads into
// coffer and injects resulting secret IDs onto provider_credentials rows before insert.
//
// When coffer is disabled (typical lightweight test configs), provider_credentials
// rows are still inserted with synthetic secret IDs so migration output remains
// structurally complete in tests/minimal environments.
func materializeProviderCredentialSecrets(ctx context.Context, store *storev2.Store, rows *V2TranslatedData) ([]ulid.ULID, error) {
	if len(rows.ProviderCredentials) == 0 || len(rows.Credentials) == 0 {
		return nil, nil
	}
	if len(rows.ProviderCredentials) != len(rows.Credentials) {
		return nil, fmt.Errorf("backup: provider_credentials and credentials length mismatch")
	}

	conf, err := config.Get()
	if err != nil {
		return nil, err
	}
	if !conf.Coffer.Enabled {
		// Test and minimal configs commonly disable coffer. Keep provider credential
		// rows by assigning synthetic secret IDs and companion coffer_secrets rows so
		// FK constraints still hold.
		if len(rows.CofferKeys) == 0 {
			rows.CofferKeys = append(rows.CofferKeys, &v2models.CofferKey{
				KeyID:         []byte("v1v2-synthetic-coffer-key"),
				Namespace:     coffer.ProviderCredentialsNamespace,
				LockerEdition: "v1",
				Shibboleth:    []byte("v1v2"),
				Active:        true,
				Created:       fields.TimeNow(),
			})
		}
		keyID := append([]byte(nil), rows.CofferKeys[0].KeyID...)
		if len(keyID) == 0 {
			return nil, fmt.Errorf("backup: coffer disabled fallback requires non-empty key id")
		}

		now := fields.TimeNow()
		existingSecrets := make(map[ulid.ULID]struct{}, len(rows.CofferSecrets))
		for _, row := range rows.CofferSecrets {
			existingSecrets[row.ID] = struct{}{}
		}
		for _, row := range rows.ProviderCredentials {
			if row.SecretID.IsZero() {
				row.SecretID = ulid.Make()
			}
			if row.Created.IsZero() {
				row.Created = now
			}
			if row.Modified.IsZero() {
				row.Modified = row.Created
			}
			if _, ok := existingSecrets[row.SecretID]; ok {
				continue
			}
			rows.CofferSecrets = append(rows.CofferSecrets, &v2models.CofferSecret{
				BaseModel: tidal.BaseModel{
					ID:       row.SecretID,
					Created:  now,
					Modified: now,
				},
				Namespace:  coffer.ProviderCredentialsNamespace,
				Ciphertext: []byte("coffer-disabled-placeholder"),
				KeyID:      append([]byte(nil), keyID...),
			})
			existingSecrets[row.SecretID] = struct{}{}
		}
		rows.Credentials = nil
		return nil, nil
	}
	if err = coffer.Init(ctx, store, conf.Coffer); err != nil {
		return nil, err
	}

	created := make([]ulid.ULID, 0, len(rows.Credentials))
	for i, creds := range rows.Credentials {
		if creds == nil {
			continue
		}
		secretID, err := coffer.StoreCredentials(ctx, coffer.ProviderCredentialsNamespace, creds)
		if err != nil {
			return created, err
		}
		created = append(created, secretID)
		rows.ProviderCredentials[i].SecretID = secretID
		if rows.ProviderCredentials[i].Created.IsZero() {
			rows.ProviderCredentials[i].Created = fields.TimeNow()
		}
		if rows.ProviderCredentials[i].Modified.IsZero() {
			rows.ProviderCredentials[i].Modified = rows.ProviderCredentials[i].Created
		}
	}

	return created, nil
}

// cleanupCredentialSecrets best-effort deletes newly created provider credential
// secrets when restore aborts before commit.
func cleanupCredentialSecrets(ctx context.Context, ids []ulid.ULID) error {
	var out error
	for _, secretID := range ids {
		if err := coffer.DeleteCredentialsUnlessFK(ctx, coffer.ProviderCredentialsNamespace, secretID); err != nil {
			out = errors.Join(out, err)
		}
	}
	return out
}

// insertMediaInDependencyOrder inserts media rows with converted_from dependencies.
func insertMediaInDependencyOrder(tx *storev2.Txn, rows []*v2models.Media) error {
	inserted := make(map[ulid.ULID]struct{}, len(rows))
	remaining := append([]*v2models.Media(nil), rows...)

	for len(remaining) > 0 {
		progress := false
		next := make([]*v2models.Media, 0, len(remaining))
		for _, row := range remaining {
			if row.ConvertedFrom.Valid {
				if _, ok := inserted[row.ConvertedFrom.ULID]; !ok {
					next = append(next, row)
					continue
				}
			}
			if _, err := tx.InsertMedia(row); err != nil {
				return err
			}
			inserted[row.ID] = struct{}{}
			progress = true
		}
		if !progress {
			return fmt.Errorf("backup: unresolved media converted_from dependency cycle")
		}
		remaining = next
	}
	return nil
}

// insertCommentsInDependencyOrder inserts comments with reply_to dependencies.
func insertCommentsInDependencyOrder(tx *storev2.Txn, rows []*v2models.Comment) error {
	inserted := make(map[ulid.ULID]struct{}, len(rows))
	remaining := append([]*v2models.Comment(nil), rows...)

	for len(remaining) > 0 {
		progress := false
		next := make([]*v2models.Comment, 0, len(remaining))
		for _, row := range remaining {
			if row.ReplyTo.Valid {
				if _, ok := inserted[row.ReplyTo.ULID]; !ok {
					next = append(next, row)
					continue
				}
			}
			if _, err := tx.InsertComment(row); err != nil {
				return err
			}
			inserted[row.ID] = struct{}{}
			progress = true
		}
		if !progress {
			return fmt.Errorf("backup: unresolved comment reply_to dependency cycle")
		}
		remaining = next
	}
	return nil
}

// restoreV2MediaBlobs uploads media blobs and rewrites media.uri values in v2.
func restoreV2MediaBlobs(ctx context.Context, tx *storev2.Txn, zr *zip.Reader, blobStore blobs.Store) error {
	for _, f := range zr.File {
		if !strings.HasPrefix(f.Name, "media/") || strings.Count(f.Name, "/") != 1 {
			continue
		}

		idStr := strings.TrimPrefix(f.Name, "media/")
		if idStr == "" {
			continue
		}

		id, err := ulid.Parse(idStr)
		if err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			return err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return err
		}

		uri, err := blobStore.Put(ctx, bytes.NewReader(data))
		if err != nil && !terrors.Is(err, terrors.ErrAlreadyExists) {
			return err
		}
		if _, err := tx.Exec(
			`UPDATE media SET uri = :uri WHERE id = :id`,
			sql.Named("uri", uri),
			sql.Named("id", id),
		); err != nil {
			return err
		}
	}
	return nil
}
