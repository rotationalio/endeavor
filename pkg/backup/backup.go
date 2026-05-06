// Package backup implements Endeavor database archives as .endb.zip files and validation shared by
// the CLI, HTTP backup endpoint, and restore.
//
// Archive layout (ZIP): manifest.json (written last), one JSONL file per registry table under data/
// (e.g. data/<table>.jsonl), and optional media/* blob payloads when include_media is true.
// The manifest indexes tables, row counts, per-table SHA-256 digests, and a whole-archive hash.
package backup

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/url"
	"os"
	"path"
	"runtime/debug"
	"time"

	"github.com/lib/pq"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	pgstore "go.rtnl.ai/endeavor/pkg/store/postgres"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"
)

var backupTracer = otel.Tracer("go.rtnl.ai/endeavor/pkg/backup")

// BlobReader loads raw media bytes by URI for archives that include media payloads.
type BlobReader interface {
	Get(ctx context.Context, uri string) (io.ReadCloser, error)
}

// ProgressFn reports coarse-grained backup/restore progress (stage, table, counts).
type ProgressFn func(stage, table string, current, total int)

// Backuper writes a single .endb.zip stream from a connected [store.Store].
type Backuper struct {
	Store         store.Store
	Blobs         BlobReader
	IncludeMedia  bool
	Logger        ProgressFn
	SourceDSNHint string
}

// Run snapshots registry tables inside a REPEATABLE READ read-only transaction, streams the ZIP
// (manifest last), commits, then validates when w is an *os.File. The returned report is from that
// single post-write [Validate] pass on success (nil when validation was skipped for non-file writers).
// Stdout and HTTP streaming skip validation; callers reuse the report for JSON or human summaries.
func (b *Backuper) Run(ctx context.Context, w io.Writer) (validateRep *ValidateReport, err error) {
	ctx, _, end := maybeSpan(ctx, backupTracer, "backup.run",
		trace.WithAttributes(attribute.Bool(AttrIncludeMedia, b.IncludeMedia)),
	)
	defer func() { end("backup.run done", err) }()

	// Fail fast before touching the database or opening a ZIP writer.
	if b.Store == nil {
		return nil, fmt.Errorf("backup: Store is nil")
	}
	if b.IncludeMedia && b.Blobs == nil {
		return nil, fmt.Errorf("backup: Blobs is required when IncludeMedia is true")
	}

	// Single RR boundary so COUNT and Iterate see the same row sets.
	ptx, err := beginPostgresRR(ctx, b.Store)
	if err != nil {
		return nil, err
	}
	txDone := false
	defer func() {
		if !txDone {
			_ = ptx.Rollback()
		}
	}()

	schemaVer, err := ptx.MaxMigrationID()
	if err != nil {
		return nil, err
	}

	// Manifest is written last so truncated files are missing manifest.json by construction.
	zw := zip.NewWriter(w)
	zipClosed := false
	defer func() {
		if !zipClosed {
			_ = zw.Close()
		}
	}()

	manifest := Manifest{
		FormatVersion:   SupportedFormatVersion,
		ModelVersion:    models.Version,
		SchemaVersion:   schemaVer,
		EndeavorVersion: pkg.Version(false),
		GitCommit:       readGitCommit(),
		CreatedAt:       time.Now().UTC(),
		Hostname:        hostnameOrUnknown(),
		SourceDSN:       sanitizeDSN(b.SourceDSNHint),
		IncludeMedia:    b.IncludeMedia,
		Tables:          make(map[string]TableEntry),
	}

	// Concatenate per-table SHA-256 digests in registry order to build archive_sha256.
	agg := sha256.New()
	totalTables := len(models.Registry())
	for i, entry := range models.Registry() {
		if b.Logger != nil {
			b.Logger("backup", entry.Table, i+1, totalTables)
		}
		ctx, _, tEnd := maybeSpan(ctx, backupTracer, "backup.table",
			trace.WithAttributes(attribute.String(AttrTable, entry.Table)),
		)
		nrows, hexSum, nbytes, err := b.writeTableJSONL(ctx, ptx, zw, &manifest, entry)
		tEnd("backup.table done", err)
		if err != nil {
			return nil, err
		}
		decoded, _ := hex.DecodeString(hexSum)
		agg.Write(decoded)
		rlog.InfoAttrs(ctx, "endb table backup complete",
			slog.String(AttrTable, entry.Table),
			slog.Int(AttrRows, nrows),
			slog.Int(AttrBytes, nbytes),
			slog.String("endb.sha256", hexSum),
		)
	}

	// Optional media/* members: default off to keep archives row-only and smaller.
	if b.IncludeMedia {
		if err = b.writeMediaPayloads(ctx, ptx, zw); err != nil {
			return nil, err
		}
	}

	manifest.ArchiveSHA256 = hex.EncodeToString(agg.Sum(nil))

	// Flush manifest only after all table (and optional media) entries succeeded.
	mw, err := zw.Create("manifest.json")
	if err != nil {
		return nil, err
	}
	enc := json.NewEncoder(mw)
	enc.SetIndent("", "  ")
	if err = enc.Encode(&manifest); err != nil {
		return nil, err
	}

	if err = zw.Close(); err != nil {
		return nil, err
	}
	zipClosed = true

	if err = ptx.Commit(); err != nil {
		return nil, err
	}
	txDone = true

	// Seekable file: re-read for Validate. Pipes and HTTP responses cannot seek; log and skip.
	if f, ok := w.(*os.File); ok {
		if syncErr := f.Sync(); syncErr != nil {
			rlog.WarnAttrs(ctx, "endb backup file sync", slog.Any("err", syncErr))
		}
		ctx, _, vEnd := maybeSpan(ctx, backupTracer, "backup.validate")
		ra, size, oerr := openReaderAtFile(f.Name())
		if oerr != nil {
			vEnd("backup.validate open failed", oerr)
			return nil, oerr
		}
		validateRep, verr := Validate(ctx, ra, size, f.Name())
		ra.Close()
		vEnd("backup.validate", verr)
		if verr != nil {
			return validateRep, verr
		}
		rlog.InfoAttrs(ctx, "endb backup validated", slog.Bool(AttrValidated, true))
		return validateRep, nil
	}

	teltrace.AddSpanEvent(ctx, "post_write_validation_skipped")
	rlog.WarnAttrs(ctx, "endb post-write validation skipped (non-file writer)",
		slog.Bool(AttrValidated, false),
	)
	return nil, nil
}

// ============================================================
// Internal helpers
// ============================================================

// writeTableJSONL streams one registry table to data/<table>.jsonl and updates manifest row count and SHA256.
func (b *Backuper) writeTableJSONL(ctx context.Context, ptx *pgstore.Tx, zw *zip.Writer, manifest *Manifest, entry models.Entry) (rows int, shaHex string, nbytes int, err error) {
	// COUNT(*) is a cheap consistency check against the streamed row iterator.
	var count int
	countSQL := fmt.Sprintf(`SELECT COUNT(*) FROM %s`, pq.QuoteIdentifier(entry.Table))
	if err = ptx.QueryRow(countSQL).Scan(&count); err != nil {
		return 0, "", 0, err
	}

	fh, err := zw.CreateHeader(&zip.FileHeader{
		Name:   path.Join("data", entry.Table+".jsonl"),
		Method: zip.Deflate,
	})
	if err != nil {
		return 0, "", 0, err
	}

	// Hash the exact bytes written to the ZIP (same bytes operators can unzip and inspect).
	h := sha256.New()
	mw := io.MultiWriter(fh, h)
	nbytes = 0

	visitor := func(m models.Model) error {
		raw, err := json.Marshal(m)
		if err != nil {
			return err
		}
		env := map[string]json.RawMessage{
			"type":    mustRawJSON(entry.Table),
			"version": mustRawJSON(models.Version),
			"model":   raw,
		}
		line, err := json.Marshal(env)
		if err != nil {
			return err
		}
		if _, err = mw.Write(line); err != nil {
			return err
		}
		if _, err = mw.Write([]byte{'\n'}); err != nil {
			return err
		}
		nbytes += len(line) + 1
		rows++
		return nil
	}

	// Stream rows in PK order; visitor builds one JSONL envelope per line.
	if err = ptx.Iterate(ctx, entry.Table, visitor); err != nil {
		return 0, "", 0, err
	}
	if rows != count {
		return 0, "", 0, fmt.Errorf("backup: COUNT %d != streamed rows %d for %s", count, rows, entry.Table)
	}

	sum := h.Sum(nil)
	shaHex = hex.EncodeToString(sum)
	manifest.Tables[entry.Table] = TableEntry{Rows: rows, SHA256: shaHex}
	return rows, shaHex, nbytes, nil
}

// writeMediaPayloads copies blob bytes from [Backuper.Blobs] into media/<id> when [Backuper.IncludeMedia] is set.
func (b *Backuper) writeMediaPayloads(ctx context.Context, ptx *pgstore.Tx, zw *zip.Writer) error {
	return ptx.Iterate(ctx, "media", func(m models.Model) error {
		media := m.(*models.Media)
		rc, err := b.Blobs.Get(ctx, media.URI)
		if err != nil {
			return err
		}
		defer rc.Close()
		data, err := io.ReadAll(rc)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		if !bytes.Equal(sum[:], media.Checksum) {
			return fmt.Errorf("%w: media %s", ErrMediaChecksumMismatch, media.ID.String())
		}
		name := path.Join("media", media.ID.String())
		wf, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate})
		if err != nil {
			return err
		}
		_, err = wf.Write(data)
		return err
	})
}

// mustRawJSON returns a JSON string literal as [json.RawMessage]; panics only on impossible marshal errors.
func mustRawJSON(s string) json.RawMessage {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return json.RawMessage(b)
}

// beginPostgresRR starts a REPEATABLE READ read-only Postgres transaction required for consistent backup snapshots.
func beginPostgresRR(ctx context.Context, st store.Store) (*pgstore.Tx, error) {
	tx, err := st.Begin(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	ptx, ok := tx.(*pgstore.Tx)
	if !ok {
		_ = tx.Rollback()
		return nil, fmt.Errorf("backup: postgres store required")
	}
	return ptx, nil
}

// sanitizeDSN strips passwords from a DSN for manifest metadata so archives are safer to share.
func sanitizeDSN(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "invalid-dsn"
	}
	return fmt.Sprintf("%s://%s%s", u.Scheme, u.Host, u.Path)
}

// hostnameOrUnknown returns the OS hostname for manifest provenance, or "unknown" if lookup fails.
func hostnameOrUnknown() string {
	h, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return h
}

// readGitCommit returns a short VCS revision from build info when present (embedded in manifest).
func readGitCommit() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, s := range bi.Settings {
		if s.Key == "vcs.revision" {
			if len(s.Value) > 12 {
				return s.Value[:12]
			}
			return s.Value
		}
	}
	return ""
}

// openReaderAtFile returns an [io.ReaderAt] backed by the named path (caller closes).
func openReaderAtFile(name string) (*os.File, int64, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, 0, err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, 0, err
	}
	return f, st.Size(), nil
}
