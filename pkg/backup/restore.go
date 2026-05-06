package backup

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/blobs"
	endeavorerrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/endb"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// ============================================================
// Restore
// ============================================================
//
// Validates the archive before connecting for writes, loads JSONL in registry order inside one
// deferred-constraint transaction, optionally restores media blobs, then refreshes dashboard_summary.

var restoreTracer = otel.Tracer("go.rtnl.ai/endeavor/pkg/backup")

// Restorer loads an archive into a connected [store.Store] that implements [endb.RestoreStore]
// (Postgres in this codebase).
type Restorer struct {
	Store  store.Store
	Blobs  blobs.Store // optional when archive has include_media=false; required for media restore
	Mode   txn.RestoreMode
	DryRun bool
	Logger ProgressFn
	// ArchiveSource is optional metadata for [ValidateReport.Source] (e.g. CLI file path or "<stdio>").
	ArchiveSource string
}

// Run validates the archive first, then (unless dry-run) loads rows in a single transaction with
// SET CONSTRAINTS ALL DEFERRED, rewrites blob URIs when the archive includes media, commits, and
// best-effort refreshes the dashboard materialized view. The returned report is always the result
// of that initial [Validate] pass when non-nil, including on errors after validation succeeded.
func (r *Restorer) Run(ctx context.Context, ra io.ReaderAt, size int64) (report *ValidateReport, err error) {
	ctx, _, end := maybeSpan(ctx, restoreTracer, "restore.run",
		trace.WithAttributes(
			attribute.String(AttrMode, restoreModeString(r.Mode)),
			attribute.Bool(AttrDryRun, r.DryRun),
		),
	)
	defer func() { end("restore.run done", err) }()

	// Validate before opening a write path so corrupt ZIPs fail with no database side effects.
	ctx, _, vEnd := maybeSpan(ctx, restoreTracer, "restore.validate")
	report, err = Validate(ctx, ra, size, r.ArchiveSource)
	vEnd("restore.validate", err)
	if err != nil {
		return report, err
	}
	if !report.OK {
		return report, fmt.Errorf("backup: validate failed: %s", strings.Join(report.Errors, "; "))
	}

	// Re-open the ZIP for manifest + JSONL.
	zr, err := zip.NewReader(ra, size)
	if err != nil {
		return report, err
	}
	// Manifest lookup matches [ReadManifestFromArchive] (first manifest.json in zr).
	manifest, err := ReadManifestFromZip(zr)
	if err != nil {
		return report, err
	}

	if manifest.ModelVersion != models.Version {
		return report, fmt.Errorf("%w: %q", ErrUnknownModelVersion, manifest.ModelVersion)
	}

	rs, ok := r.Store.(endb.RestoreStore)
	if !ok {
		return report, fmt.Errorf("backup: restore requires a store that implements endb.RestoreStore (e.g. postgres)")
	}
	dbSchema, err := rs.MaxMigrationSchemaID(ctx)
	if err != nil {
		return report, err
	}
	if dbSchema != manifest.SchemaVersion {
		return report, fmt.Errorf("%w: db=%d archive=%d", ErrSchemaMismatch, dbSchema, manifest.SchemaVersion)
	}

	// Dry-run exercises the same JSONL decode path as load without mutating the database.
	if r.DryRun {
		if err = scanAllTablesJSONL(zr, manifest); err != nil {
			return report, err
		}
		rlog.InfoAttrs(ctx, "endb restore dry-run complete", slog.Bool(AttrDryRun, true))
		return report, nil
	}

	if manifest.IncludeMedia && r.Blobs == nil {
		return report, fmt.Errorf("backup: Blobs is required when archive include_media is true")
	}

	// One write transaction: deferred constraints tolerate registry order despite the agents↔BAO cycle.
	rtx, err := rs.BeginRestoreTx(ctx)
	if err != nil {
		return report, err
	}
	committed := false
	defer func() {
		if !committed {
			_ = rtx.Rollback()
		}
	}()

	if err = rtx.DeferReferentialConstraints(ctx); err != nil {
		return report, err
	}

	// Prepare target tables: refuse non-empty data, or truncate everything, or leave rows for upsert/skip.
	switch r.Mode {
	case txn.ModeRequireEmpty:
		if err = rtx.AssertRegistryTablesEmpty(ctx); err != nil {
			return report, err
		}
	case txn.ModeTruncateReplace:
		if err = rtx.TruncateRegistryTables(ctx); err != nil {
			return report, err
		}
	case txn.ModeUpsert, txn.ModeSkipExisting:
		// Inserts merge or skip against existing rows; no truncate.

	default:
		return report, fmt.Errorf("backup: unknown restore mode %v", r.Mode)
	}

	// INSERT each table's JSONL in registry order (matches backup and manifest archive_sha256 chain).
	total := len(models.Registry())
	for i, entry := range models.Registry() {
		if r.Logger != nil {
			r.Logger("restore", entry.Table, i+1, total)
		}
		ctx, _, tEnd := maybeSpan(ctx, restoreTracer, "restore.table",
			trace.WithAttributes(attribute.String(AttrTable, entry.Table)),
		)
		n, lerr := loadTableJSONL(ctx, rtx, zr, entry.Table, manifest, r.Mode)
		tEnd("restore.table done", lerr)
		if lerr != nil {
			return report, lerr
		}
		rlog.InfoAttrs(ctx, "endb table restore complete",
			slog.String(AttrTable, entry.Table),
			slog.Int(AttrRows, n),
		)
	}

	// Put raw bytes into blob storage, then point media.uri at the new keys (rows already reference IDs).
	if manifest.IncludeMedia && r.Blobs != nil {
		if err = r.restoreMediaBlobs(ctx, rtx, zr); err != nil {
			return report, err
		}
	}

	if err = rtx.Commit(); err != nil {
		return report, err
	}
	committed = true

	// Match post-migration behavior: refresh the summary MV when possible; failure is logged only.
	if rerr := rs.RefreshDashboardSummary(ctx); rerr != nil {
		teltrace.AddSpanEvent(ctx, "mv_refresh_failed", attribute.String("error", rerr.Error()))
		rlog.WarnAttrs(ctx, "endb materialized view refresh failed",
			slog.String("view", "dashboard_summary"),
			slog.Any("err", rerr),
		)
	}

	rlog.InfoAttrs(ctx, "endb restore committed", slog.Bool(AttrValidated, true))
	return report, nil
}

// ============================================================
// Internal helpers
// ============================================================

// restoreModeString maps restore modes to stable log and trace attribute values.
func restoreModeString(m txn.RestoreMode) string {
	switch m {
	case txn.ModeRequireEmpty:
		return "require-empty"
	case txn.ModeTruncateReplace:
		return "truncate-replace"
	case txn.ModeUpsert:
		return "upsert"
	case txn.ModeSkipExisting:
		return "skip-existing"
	default:
		return fmt.Sprintf("unknown(%d)", m)
	}
}

// zipDataJSONL finds the data/<table>.jsonl member in the archive.
func zipDataJSONL(zr *zip.Reader, table string) (*zip.File, error) {
	zpath := path.Join("data", table+".jsonl")
	for _, f := range zr.File {
		if f.Name == zpath {
			return f, nil
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrManifestMissingTable, zpath)
}

// loadTableJSONL decodes each JSONL line and calls [txn.Txn.Load] for the table's rows.
func loadTableJSONL(ctx context.Context, rtx endb.RestoreTxn, zr *zip.Reader, table string, manifest *Manifest, mode txn.RestoreMode) (int, error) {
	zf, err := zipDataJSONL(zr, table)
	if err != nil {
		return 0, err
	}
	rc, err := zf.Open()
	if err != nil {
		return 0, err
	}
	defer rc.Close()

	entry, ok := models.Lookup(table)
	if !ok {
		return 0, ErrUnknownTable
	}

	// Allow large lines so wide JSONB rows match validate.go limits.
	sc := bufio.NewScanner(rc)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	n := 0
	for sc.Scan() {
		line := sc.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var env jsonlEnvelope
		if err := json.Unmarshal(line, &env); err != nil {
			return n, err
		}
		if env.Type != table {
			return n, fmt.Errorf("%w: want %s", ErrUnexpectedRowType, table)
		}
		if env.Version != manifest.ModelVersion {
			return n, ErrRowVersionMismatch
		}
		m := entry.New()
		if err := json.Unmarshal(env.Model, m); err != nil {
			return n, err
		}
		if err := rtx.Load(ctx, table, mode, m); err != nil {
			return n, err
		}
		n++
	}
	return n, sc.Err()
}

// scanAllTablesJSONL runs the JSONL decode path for every table without calling Load (dry-run).
func scanAllTablesJSONL(zr *zip.Reader, manifest *Manifest) error {
	for _, entry := range models.Registry() {
		if _, err := scanTableJSONL(zr, entry.Table, manifest); err != nil {
			return err
		}
	}
	return nil
}

// scanTableJSONL mirrors loadTableJSONL parsing for a single table and returns the row count.
func scanTableJSONL(zr *zip.Reader, table string, manifest *Manifest) (int, error) {
	zf, err := zipDataJSONL(zr, table)
	if err != nil {
		return 0, err
	}
	rc, err := zf.Open()
	if err != nil {
		return 0, err
	}
	defer rc.Close()

	regEntry, ok := models.Lookup(table)
	if !ok {
		return 0, ErrUnknownTable
	}

	sc := bufio.NewScanner(rc)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	n := 0
	for sc.Scan() {
		line := sc.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var env jsonlEnvelope
		if err := json.Unmarshal(line, &env); err != nil {
			return n, err
		}
		if env.Type != table {
			return n, fmt.Errorf("%w: want %s", ErrUnexpectedRowType, table)
		}
		if env.Version != manifest.ModelVersion {
			return n, ErrRowVersionMismatch
		}
		m := regEntry.New()
		if err := json.Unmarshal(env.Model, m); err != nil {
			return n, err
		}
		n++
	}
	return n, sc.Err()
}

// restoreMediaBlobs uploads each media/<id> payload through [Restorer.Blobs], then UPDATEs media.uri.
func (r *Restorer) restoreMediaBlobs(ctx context.Context, rtx endb.RestoreTxn, zr *zip.Reader) error {
	for _, f := range zr.File {
		// Accept only top-level media/<id> files (ignore nested paths and directory placeholders).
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
		uri, err := r.Blobs.Put(ctx, bytes.NewReader(data))
		if err != nil && !errors.Is(err, endeavorerrs.ErrAlreadyExists) {
			return err
		}
		if err = rtx.SetMediaURI(ctx, id, uri); err != nil {
			return err
		}
	}
	return nil
}
