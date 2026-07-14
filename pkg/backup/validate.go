package backup

import (
	"archive/zip"
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"path"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/backup/archivev1"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

var validateTracer = otel.Tracer("go.rtnl.ai/endeavor/pkg/backup")

// ValidateReport is a machine-readable summary produced by [Validate] and optional JSON export.
type ValidateReport struct {
	BackupVersion string                 `json:"backup_version"`
	ModelVersion  string                 `json:"model_version"`
	SchemaVersion int                    `json:"schema_version"`
	Tables        map[string]TableReport `json:"tables"`
	ArchiveSHA256 string                 `json:"archive_sha256"`
	OK            bool                   `json:"ok"`
	Errors        []string               `json:"errors,omitempty"`
	GeneratedAt   time.Time              `json:"generated_at"`
	Source        string                 `json:"source,omitempty"`
}

// TableReport captures per-table validation outcomes.
type TableReport struct {
	Rows           int    `json:"rows"`
	SHA256         string `json:"sha256"`
	Expected       string `json:"expected"`
	UnexpectedRows int    `json:"unexpected_rows,omitempty"`
}

// Validate reads a ZIP via random access ([io.ReaderAt]) so central directory and payloads
// are checked without buffering the whole file, then compares hashes and JSONL shape to the manifest.
func Validate(ctx context.Context, ra io.ReaderAt, size int64, source string) (rep *ValidateReport, err error) {
	ctx, span, end := maybeSpan(ctx, validateTracer, "validate.run")
	defer func() { end("validate finished", err) }()

	rep = &ValidateReport{
		Tables:      make(map[string]TableReport),
		GeneratedAt: time.Now().UTC(),
		Source:      source,
	}

	// Open the ZIP central directory; fail fast if the archive is not a valid ZIP.
	zr, err := zip.NewReader(ra, size)
	if err != nil {
		rep.OK = false
		rep.Errors = append(rep.Errors, err.Error())
		return rep, err
	}

	files := make(map[string]*zip.File, len(zr.File))
	for _, f := range zr.File {
		files[f.Name] = f
	}

	// manifest.json is required and drives every later check.
	mf, ok := files["manifest.json"]
	if !ok {
		err = fmt.Errorf("missing manifest.json")
		rep.OK = false
		rep.Errors = append(rep.Errors, err.Error())
		return rep, err
	}

	var manifest Manifest
	if err = readJSONZipFile(mf, &manifest); err != nil {
		rep.OK = false
		rep.Errors = append(rep.Errors, err.Error())
		return rep, err
	}

	// Copy manifest metadata onto the report for JSON/text export and tracing.
	rep.BackupVersion = manifest.BackupVersion
	rep.ModelVersion = manifest.ModelVersion
	rep.SchemaVersion = manifest.SchemaVersion
	rep.ArchiveSHA256 = manifest.ArchiveSHA256

	span.SetAttributes(
		attribute.String(AttrBackupVersion, manifest.BackupVersion),
		attribute.String(AttrModelVersion, manifest.ModelVersion),
		attribute.Int(AttrSchemaVersion, manifest.SchemaVersion),
		attribute.Bool(AttrIncludeMedia, manifest.IncludeMedia),
	)

	// Manifest-level invariants before touching table payloads.
	if manifest.BackupVersion != SupportedBackupVersion {
		err = fmt.Errorf("%w: %q", ErrUnsupportedBackupVersion, manifest.BackupVersion)
		teltrace.AddSpanEvent(ctx, "validation_failed", attribute.String(AttrErrorName, "ErrUnsupportedBackupVersion"))
		rep.OK = false
		rep.Errors = append(rep.Errors, ErrUnsupportedBackupVersion.Error())
		return rep, err
	}

	if manifest.Tables == nil {
		err = ErrManifestHashMismatch
		rep.OK = false
		rep.Errors = append(rep.Errors, err.Error())
		return rep, err
	}

	// Per registry table: ZIP entry exists, byte hash and row count match manifest, JSONL rows parse.
	agg := sha256.New()
	for _, entry := range archivev1.Registry() {
		tname := entry.Table
		tmeta, _, ok := lookupManifestTable(manifest.Tables, tname)
		if !ok {
			err = fmt.Errorf("%w: %s", ErrManifestMissingTable, tname)
			teltrace.AddSpanEvent(ctx, "validation_failed", attribute.String(AttrErrorName, "ErrManifestMissingTable"))
			rep.OK = false
			rep.Errors = append(rep.Errors, err.Error())
			return rep, err
		}

		zf, _, ok := lookupDataFile(files, tname)
		if !ok {
			err = fmt.Errorf("%w: data/%s.jsonl", ErrManifestMissingTable, tname)
			teltrace.AddSpanEvent(ctx, "validation_failed", attribute.String(AttrErrorName, "ErrManifestMissingTable"))
			rep.OK = false
			rep.Errors = append(rep.Errors, err.Error())
			return rep, err
		}

		sum, nlines, err := hashZipFile(zf)
		if err != nil {
			rep.OK = false
			rep.Errors = append(rep.Errors, err.Error())
			return rep, err
		}
		hexSum := hex.EncodeToString(sum)
		rep.Tables[tname] = TableReport{Rows: nlines, SHA256: hexSum, Expected: tmeta.SHA256}

		if hexSum != tmeta.SHA256 {
			err = fmt.Errorf("%w: table %s", ErrTableHashMismatch, tname)
			teltrace.AddSpanEvent(ctx, "validation_failed", attribute.String(AttrErrorName, "ErrTableHashMismatch"))
			rep.OK = false
			rep.Errors = append(rep.Errors, err.Error())
			return rep, err
		}
		if nlines != tmeta.Rows {
			rep.Tables[tname] = TableReport{Rows: nlines, SHA256: hexSum, Expected: tmeta.SHA256, UnexpectedRows: nlines - tmeta.Rows}
			err = fmt.Errorf("%w for %s: got %d want %d", ErrRowCountMismatch, tname, nlines, tmeta.Rows)
			teltrace.AddSpanEvent(ctx, "validation_failed", attribute.String(AttrErrorName, "ErrRowCountMismatch"))
			rep.OK = false
			rep.Errors = append(rep.Errors, err.Error())
			return rep, err
		}

		if err = validateJSONLLines(ctx, zf, tname, manifest.ModelVersion, entry); err != nil {
			teltrace.AddSpanEvent(ctx, "validation_failed", attribute.String(AttrErrorName, err.Error()))
			rep.OK = false
			rep.Errors = append(rep.Errors, err.Error())
			return rep, err
		}

		decoded, _ := hex.DecodeString(hexSum)
		agg.Write(decoded)
	}

	// Reject stray data/*.jsonl members that are not listed on the manifest.
	for name := range files {
		if strings.HasPrefix(name, "data/") && strings.HasSuffix(name, ".jsonl") {
			base := strings.TrimSuffix(strings.TrimPrefix(name, "data/"), ".jsonl")
			if _, ok := archivev1.Lookup(base); !ok {
				err = fmt.Errorf("%w: %s", ErrUnexpectedEntry, name)
				teltrace.AddSpanEvent(ctx, "validation_failed", attribute.String(AttrErrorName, "ErrUnexpectedEntry"))
				rep.OK = false
				rep.Errors = append(rep.Errors, err.Error())
				return rep, err
			}
		}
	}

	// Top-level archive hash must match the manifest (built from per-table hashes in registry order).
	computedArchive := hex.EncodeToString(agg.Sum(nil))
	if computedArchive != manifest.ArchiveSHA256 {
		err = ErrArchiveHashMismatch
		teltrace.AddSpanEvent(ctx, "validation_failed", attribute.String(AttrErrorName, "ErrArchiveHashMismatch"))
		rep.OK = false
		rep.Errors = append(rep.Errors, err.Error())
		return rep, err
	}

	// When the archive includes media, every media row's checksum must match media/<id> bytes.
	if manifest.IncludeMedia {
		if err = validateMediaFiles(files, manifest); err != nil {
			teltrace.AddSpanEvent(ctx, "validation_failed", attribute.String(AttrErrorName, err.Error()))
			rep.OK = false
			rep.Errors = append(rep.Errors, err.Error())
			return rep, err
		}
	}

	rep.OK = true
	return rep, nil
}

// WriteJSON writes the report as indented JSON.
func (r *ValidateReport) WriteJSON(w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

// WriteText prints a compact, human-readable validation summary.
func (r *ValidateReport) WriteText(w io.Writer) error {
	title := r.Source
	if title == "" {
		title = "(archive)"
	}
	var b strings.Builder

	// Header: provenance title and version fields.
	fmt.Fprintf(&b, "Validation Report (%s)\n", title)
	fmt.Fprintf(&b, "  backup_version: %s\n", r.BackupVersion)
	fmt.Fprintf(&b, "  model_version:  %s\n", r.ModelVersion)
	fmt.Fprintf(&b, "  schema_version: %d\n", r.SchemaVersion)
	fmt.Fprintf(&b, "  archive_sha256: %s\n", truncateHex(r.ArchiveSHA256, 16))

	// Single-line pass/fail for quick scanning.
	if r.OK {
		fmt.Fprintf(&b, "  status:         OK\n\n")
	} else {
		fmt.Fprintf(&b, "  status:         FAILED\n\n")
	}

	// Per-table grid in registry order (missing tables show as dashes).
	fmt.Fprintf(&b, "  %-30s %6s  %s\n", "TABLE", "ROWS", "SHA256")
	for _, entry := range archivev1.Registry() {
		tr, ok := r.Tables[entry.Table]
		if !ok {
			fmt.Fprintf(&b, "  %-30s %6s  %s\n", entry.Table, "-", "-")
			continue
		}
		fmt.Fprintf(&b, "  %-30s %6d  %s\n", entry.Table, tr.Rows, truncateHex(tr.SHA256, 12))
	}

	// Typed error names from validation (empty when OK).
	if len(r.Errors) > 0 {
		fmt.Fprintf(&b, "\nErrors:\n")
		for _, e := range r.Errors {
			fmt.Fprintf(&b, "  - %s\n", e)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// lookupManifestTable accepts both the canonical v1 table name and the
// historical unsuffixed spelling used by some archives.
func lookupManifestTable(tables map[string]TableEntry, table string) (TableEntry, string, bool) {
	for _, name := range archivev1.TableNames(table) {
		if entry, ok := tables[name]; ok {
			return entry, name, true
		}
	}
	return TableEntry{}, "", false
}

// lookupDataFile accepts both data/foo_v1.jsonl and data/foo.jsonl.
func lookupDataFile(files map[string]*zip.File, table string) (*zip.File, string, bool) {
	for _, name := range archivev1.TableNames(table) {
		zpath := path.Join("data", name+".jsonl")
		if file, ok := files[zpath]; ok {
			return file, zpath, true
		}
	}
	return nil, "", false
}

// truncateHex shortens long hex digests for human-readable report output.
func truncateHex(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

// readJSONZipFile decodes one ZIP member's JSON into dst (small files such as manifest.json).
func readJSONZipFile(f *zip.File, dst any) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	dec := json.NewDecoder(rc)
	return dec.Decode(dst)
}

// hashZipFile returns SHA256 of the raw member bytes and the number of non-empty JSONL lines.
func hashZipFile(f *zip.File) (sum []byte, lines int, err error) {
	rc, err := f.Open()
	if err != nil {
		return nil, 0, err
	}
	defer rc.Close()
	h := sha256.New()
	sc := bufio.NewScanner(rc)
	// Lines can be large (generations); allow bigger than default 64K.
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		line := sc.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		h.Write(line)
		h.Write([]byte{'\n'})
		lines++
	}
	if err = sc.Err(); err != nil {
		return nil, 0, err
	}
	return h.Sum(nil), lines, nil
}

type jsonlEnvelope struct {
	Type    string          `json:"type"`
	Version string          `json:"version"`
	Model   json.RawMessage `json:"model"`
}

// validateJSONLLines checks each JSONL envelope matches the expected table and model version and unmarshals models.
func validateJSONLLines(ctx context.Context, zf *zip.File, table, modelVer string, entry archivev1.Entry) error {
	_ = ctx
	rc, err := zf.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	sc := bufio.NewScanner(rc)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	lineNum := 0
	for sc.Scan() {
		lineNum++
		line := sc.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var env jsonlEnvelope
		if err := json.Unmarshal(line, &env); err != nil {
			return fmt.Errorf("line %d: %w", lineNum, err)
		}
		if env.Version != modelVer {
			return fmt.Errorf("line %d: %w", lineNum, ErrRowVersionMismatch)
		}
		if !archivev1.TableMatches(table, env.Type) {
			return fmt.Errorf("line %d: %w", lineNum, ErrUnexpectedRowType)
		}
		m := entry.New()
		if err := json.Unmarshal(env.Model, m); err != nil {
			return fmt.Errorf("line %d: %w", lineNum, err)
		}
	}
	return sc.Err()
}

// validateMediaFiles verifies media_v1.jsonl references against media/* payload bytes when include_media is true.
func validateMediaFiles(files map[string]*zip.File, _ Manifest) error {
	mf, _, ok := lookupDataFile(files, "media_v1")
	if !ok {
		return nil
	}
	rc, err := mf.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	sc := bufio.NewScanner(rc)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	lineNum := 0
	for sc.Scan() {
		line := sc.Bytes()
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		lineNum++
		var env jsonlEnvelope
		if err := json.Unmarshal(line, &env); err != nil {
			return err
		}
		var media archivev1.Media
		if err := json.Unmarshal(env.Model, &media); err != nil {
			return err
		}
		zpath := path.Join("media", media.ID.String())
		zff, ok := files[zpath]
		if !ok {
			return fmt.Errorf("%w: missing %s", ErrMediaChecksumMismatch, zpath)
		}
		data, err := readZipFileAll(zff)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		if !bytes.Equal(sum[:], media.Checksum) {
			return fmt.Errorf("%w: %s", ErrMediaChecksumMismatch, zpath)
		}
	}
	return sc.Err()
}

// readZipFileAll reads an entire ZIP member into memory (used for small media payloads in validation).
func readZipFileAll(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}
