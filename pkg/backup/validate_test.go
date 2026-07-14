// Package backup_test contains all tests for [backup.Validate]: invalid ZIP input, synthetic in-memory
// .endb.zip archives (hash drift, JSONL shape, manifest edge cases), and shared helpers used by
// [postgres_e2e_test.go] to build coherent manifests without a live database.
package backup_test

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"

	"go.rtnl.ai/endeavor/pkg/backup"
	models "go.rtnl.ai/endeavor/pkg/backup/archivev1"
)

// emptyJSONLHash is SHA256("") with a trailing newline, matching an empty JSONL member per table.
const emptyJSONLHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

// archiveSHA256FromTableHashes recomputes manifest.archive_sha256 the same way production backup does.
func archiveSHA256FromTableHashes(t *testing.T, hexDigestsInRegistryOrder []string) string {
	t.Helper()
	agg := sha256.New()
	for _, hx := range hexDigestsInRegistryOrder {
		raw, err := hex.DecodeString(hx)
		require.NoError(t, err)
		_, _ = agg.Write(raw)
	}
	return hex.EncodeToString(agg.Sum(nil))
}

// manifestAllEmptyTables builds a coherent manifest with one empty JSONL per registry table.
func manifestAllEmptyTables(t *testing.T, schemaVersion int) backup.Manifest {
	t.Helper()
	m := backup.Manifest{
		BackupVersion:   backup.SupportedBackupVersion,
		ModelVersion:    models.Version,
		SchemaVersion:   schemaVersion,
		IncludeMedia:    false,
		Tables:          map[string]backup.TableEntry{},
		ArchiveSHA256:   "",
		EndeavorVersion: "0.0.0-test",
	}
	hashes := make([]string, 0, len(models.Registry()))
	for _, e := range models.Registry() {
		m.Tables[e.Table] = backup.TableEntry{Rows: 0, SHA256: emptyJSONLHash}
		hashes = append(hashes, emptyJSONLHash)
	}
	m.ArchiveSHA256 = archiveSHA256FromTableHashes(t, hashes)
	return m
}

// writeEndbZip returns a minimal .endb.zip byte slice: manifest.json, data/*.jsonl, and optional extra entries.
func writeEndbZip(t *testing.T, m backup.Manifest, extra map[string][]byte) []byte {
	t.Helper()
	if extra == nil {
		extra = map[string][]byte{}
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	// One empty or overridden JSONL member per registry table (manifest order is independent of ZIP order).
	for _, e := range models.Registry() {
		p := fmt.Sprintf("data/%s.jsonl", e.Table)
		w, err := zw.Create(p)
		require.NoError(t, err)
		body := extra[p]
		_, err = w.Write(body)
		require.NoError(t, err)
	}

	// Optional extra members (orphan data files, media payloads, etc.).
	for path, body := range extra {
		if strings.HasPrefix(path, "data/") {
			regPath := false
			for _, e := range models.Registry() {
				if path == fmt.Sprintf("data/%s.jsonl", e.Table) {
					regPath = true
					break
				}
			}
			if regPath {
				continue
			}
			w, err := zw.Create(path)
			require.NoError(t, err)
			_, err = w.Write(body)
			require.NoError(t, err)
			continue
		}
		w, err := zw.Create(path)
		require.NoError(t, err)
		_, err = w.Write(body)
		require.NoError(t, err)
	}

	// Manifest written last matches production backup ordering.
	mw, err := zw.Create("manifest.json")
	require.NoError(t, err)
	enc := json.NewEncoder(mw)
	enc.SetIndent("", "  ")
	require.NoError(t, enc.Encode(&m))
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

// writeUnsuffixedEndbZip writes the same archive contract using foo.jsonl and
// unsuffixed manifest table keys, matching older v1 archive producers.
func writeUnsuffixedEndbZip(t *testing.T, m backup.Manifest) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	m.Tables = make(map[string]backup.TableEntry, len(models.Registry()))

	hashes := make([]string, 0, len(models.Registry()))
	for _, entry := range models.Registry() {
		alias := strings.TrimSuffix(entry.Table, "_v1")
		empty := []byte{}
		sum := sha256.Sum256(empty)
		hexSum := hex.EncodeToString(sum[:])
		m.Tables[alias] = backup.TableEntry{Rows: 0, SHA256: hexSum}
		hashes = append(hashes, hexSum)

		w, err := zw.Create(fmt.Sprintf("data/%s.jsonl", alias))
		require.NoError(t, err)
		_, err = w.Write(empty)
		require.NoError(t, err)
	}
	m.ArchiveSHA256 = archiveSHA256FromTableHashes(t, hashes)

	mw, err := zw.Create("manifest.json")
	require.NoError(t, err)
	require.NoError(t, json.NewEncoder(mw).Encode(&m))
	require.NoError(t, zw.Close())
	return buf.Bytes()
}

func TestValidate_acceptsUnsuffixedTableNames(t *testing.T) {
	t.Parallel()

	m := manifestAllEmptyTables(t, 1)
	z := writeUnsuffixedEndbZip(t, m)

	rep, err := backup.Validate(context.Background(), bytes.NewReader(z), int64(len(z)), "unsuffixed")
	require.NoError(t, err)
	require.True(t, rep.OK)
	require.Len(t, rep.Tables, len(models.Registry()))
}

// assertValidateReportMatchesCoherentManifest requires a successful [backup.Validate] result to mirror
// manifest metadata and per-table row counts and digests (used for happy paths and ZIP layout tests).
func assertValidateReportMatchesCoherentManifest(t *testing.T, m backup.Manifest, rep *backup.ValidateReport, source string) {
	t.Helper()
	require.NotNil(t, rep)
	require.True(t, rep.OK, "expected OK report")
	require.Equal(t, source, rep.Source)
	require.Equal(t, m.BackupVersion, rep.BackupVersion)
	require.Equal(t, m.ModelVersion, rep.ModelVersion)
	require.Equal(t, m.SchemaVersion, rep.SchemaVersion)
	require.Equal(t, m.ArchiveSHA256, rep.ArchiveSHA256)
	require.Empty(t, rep.Errors)
	for _, e := range models.Registry() {
		tmeta := m.Tables[e.Table]
		tr, ok := rep.Tables[e.Table]
		require.True(t, ok, "report missing table %q", e.Table)
		require.Equal(t, tmeta.Rows, tr.Rows, "table %s row count", e.Table)
		require.Equal(t, tmeta.SHA256, tr.SHA256, "table %s computed hash", e.Table)
		require.Equal(t, tmeta.SHA256, tr.Expected, "table %s expected hash from manifest", e.Table)
	}
}

// TestValidate_notAZip ensures non-ZIP bytes fail at the zip reader and still return a structured report.
func TestValidate_notAZip(t *testing.T) {
	t.Parallel()

	// Setup: buffer that cannot parse as a ZIP central directory.
	data := []byte("not a zip file")

	// Act: Validate must return both an error and a report (operators and CLIs inspect rep before exiting).
	rep, err := backup.Validate(context.Background(), bytes.NewReader(data), int64(len(data)), "inline")

	// Assert: error from archive/zip plus a failed report carrying the same message in Errors.
	require.Error(t, err)
	require.NotNil(t, rep)
	require.False(t, rep.OK)
	require.NotEmpty(t, rep.Errors)
	// Validate copies the zip error string into Errors for machine-readable reports.
	require.Equal(t, err.Error(), rep.Errors[0])
}

// TestValidate_happyEmptyArchive is the minimal valid archive (empty tables, matching hashes).
func TestValidate_happyEmptyArchive(t *testing.T) {
	t.Parallel()

	// Setup: coherent empty archive; schema_version 11 matches a typical migrated dev database placeholder.
	m := manifestAllEmptyTables(t, 11)
	z := writeEndbZip(t, m, nil)

	// Act: full Validate pass.
	ctx := context.Background()
	rep, err := backup.Validate(ctx, bytes.NewReader(z), int64(len(z)), "test.zip")

	// Assert: no error and report matches manifest (not only rep.OK).
	require.NoError(t, err)
	assertValidateReportMatchesCoherentManifest(t, m, rep, "test.zip")
}

// TestValidate_unsupportedBackupVersion rejects unknown manifest backup_version strings.
func TestValidate_unsupportedBackupVersion(t *testing.T) {
	t.Parallel()

	// Setup: corrupt backup_version while everything else stays internally consistent.
	m := manifestAllEmptyTables(t, 1)
	m.BackupVersion = "99"
	z := writeEndbZip(t, m, nil)

	// Act + assert: typed ErrUnsupportedBackupVersion.
	_, err := backup.Validate(context.Background(), bytes.NewReader(z), int64(len(z)), "x")
	require.Error(t, err)
	require.True(t, errors.Is(err, backup.ErrUnsupportedBackupVersion), "got %v", err)
}

// TestValidate_manifestTablesNil catches a corrupt manifest missing the tables map.
func TestValidate_manifestTablesNil(t *testing.T) {
	t.Parallel()

	// Setup: manifest decodes but tables map is nil (internal inconsistency).
	m := manifestAllEmptyTables(t, 1)
	m.Tables = nil
	z := writeEndbZip(t, m, nil)

	// Act + assert.
	_, err := backup.Validate(context.Background(), bytes.NewReader(z), int64(len(z)), "x")
	require.ErrorIs(t, err, backup.ErrManifestHashMismatch)
}

// TestValidate_manifestMissingZipEntry requires every manifest table to have a data/*.jsonl member.
func TestValidate_manifestMissingZipEntry(t *testing.T) {
	t.Parallel()

	// Setup: manifest lists users_v1 but ZIP omits data/users_v1.jsonl (hand-built ZIP).
	m := manifestAllEmptyTables(t, 1)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range models.Registry() {
		if e.Table == "users_v1" {
			continue
		}
		p := fmt.Sprintf("data/%s.jsonl", e.Table)
		w, err := zw.Create(p)
		require.NoError(t, err)
		_, err = w.Write(nil)
		require.NoError(t, err)
	}
	mw, err := zw.Create("manifest.json")
	require.NoError(t, err)
	require.NoError(t, json.NewEncoder(mw).Encode(&m))
	require.NoError(t, zw.Close())
	z := buf.Bytes()

	// Act + assert: missing ZIP member for a manifest table.
	_, err = backup.Validate(context.Background(), bytes.NewReader(z), int64(len(z)), "x")
	require.Error(t, err)
	require.True(t, errors.Is(err, backup.ErrManifestMissingTable), "got %v", err)
}

// TestValidate_tableHashMismatch fires when on-disk JSONL bytes disagree with manifest per-table SHA256.
func TestValidate_tableHashMismatch(t *testing.T) {
	t.Parallel()

	// Setup: manifest claims wrong digest for users while file stays empty JSONL.
	m := manifestAllEmptyTables(t, 1)
	m.Tables["users_v1"] = backup.TableEntry{Rows: 0, SHA256: strings.Repeat("a", 64)}
	hashes := make([]string, 0, len(models.Registry()))
	for _, e := range models.Registry() {
		if e.Table == "users_v1" {
			hashes = append(hashes, strings.Repeat("a", 64))
			continue
		}
		hashes = append(hashes, emptyJSONLHash)
	}
	m.ArchiveSHA256 = archiveSHA256FromTableHashes(t, hashes)
	z := writeEndbZip(t, m, nil)

	// Act + assert.
	_, err := backup.Validate(context.Background(), bytes.NewReader(z), int64(len(z)), "x")
	require.Error(t, err)
	require.True(t, errors.Is(err, backup.ErrTableHashMismatch), "got %v", err)
}

// TestValidate_archiveHashMismatch fires when the chained table hashes do not match manifest.archive_sha256.
func TestValidate_archiveHashMismatch(t *testing.T) {
	t.Parallel()

	// Setup: per-table rows OK but top-level archive_sha256 is wrong.
	m := manifestAllEmptyTables(t, 1)
	m.ArchiveSHA256 = strings.Repeat("b", 64)
	z := writeEndbZip(t, m, nil)

	// Act + assert.
	_, err := backup.Validate(context.Background(), bytes.NewReader(z), int64(len(z)), "x")
	require.ErrorIs(t, err, backup.ErrArchiveHashMismatch)
}

// TestValidate_unexpectedZipEntry rejects stray data/*.jsonl files not listed in the manifest.
func TestValidate_unexpectedZipEntry(t *testing.T) {
	t.Parallel()

	// Setup: extra data/*.jsonl not listed in manifest.Tables.
	m := manifestAllEmptyTables(t, 1)
	extra := map[string][]byte{
		"data/orphan.jsonl": []byte(""),
	}
	z := writeEndbZip(t, m, extra)

	// Act + assert.
	_, err := backup.Validate(context.Background(), bytes.NewReader(z), int64(len(z)), "x")
	require.Error(t, err)
	require.True(t, errors.Is(err, backup.ErrUnexpectedEntry), "got %v", err)
}

// jsonlLine builds one JSONL envelope line (with trailing newline) matching backup output shape.
func jsonlLine(table, modelVer string, modelJSON string) []byte {
	env := fmt.Sprintf(`{"type":%q,"version":%q,"model":%s}`, table, modelVer, modelJSON)
	return append([]byte(env), '\n')
}

// jsonlRecordHash returns the SHA256 hex of one JSONL line (same rule as [backup.Validate] hashing).
func jsonlRecordHash(line []byte) string {
	h := sha256.New()
	h.Write(bytes.TrimSuffix(line, []byte{'\n'}))
	h.Write([]byte{'\n'})
	return hex.EncodeToString(h.Sum(nil))
}

// TestValidate_rowVersionMismatch rejects JSONL where envelope.version differs from the manifest model.
func TestValidate_rowVersionMismatch(t *testing.T) {
	t.Parallel()

	// Setup: one valid users line but envelope.version does not match manifest.model_version.
	m := manifestAllEmptyTables(t, 1)
	m.Tables["users_v1"] = backup.TableEntry{Rows: 1, SHA256: ""} // filled below
	uid := ulid.MustParse("01JPDM0SNMKFGCV8W6QC8DZBT7")
	ts := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	u := models.User{BaseModel: models.BaseModel{ID: uid, Created: ts, Modified: ts}, Name: "x", Email: "a@b.c"}
	raw, err := json.Marshal(&u)
	require.NoError(t, err)
	line := jsonlLine("users_v1", "v0", string(raw))
	usersHash := jsonlRecordHash(line)
	m.Tables["users_v1"] = backup.TableEntry{Rows: 1, SHA256: usersHash}
	hashes := tableHashesForManifest(m)
	m.ArchiveSHA256 = archiveSHA256FromTableHashes(t, hashes)

	extra := map[string][]byte{"data/users_v1.jsonl": line}
	z := writeEndbZip(t, m, extra)

	// Act + assert.
	_, err = backup.Validate(context.Background(), bytes.NewReader(z), int64(len(z)), "x")
	require.Error(t, err)
	require.True(t, errors.Is(err, backup.ErrRowVersionMismatch), "got %v", err)
}

// TestValidate_unexpectedRowType rejects JSONL where envelope.type does not match the table file.
func TestValidate_unexpectedRowType(t *testing.T) {
	t.Parallel()

	// Setup: envelope claims type llms while the file is data/users.jsonl.
	m := manifestAllEmptyTables(t, 1)
	usersLine := jsonlLine("llms_v1", models.Version, `{"id":"01JPDM0SNMKFGCV8W6QC8DZBT8","name":"n","slug":"s","endpoint":"u"}`)
	usersHash := jsonlRecordHash(usersLine)
	m.Tables["users_v1"] = backup.TableEntry{Rows: 1, SHA256: usersHash}
	hashes := tableHashesForManifest(m)
	m.ArchiveSHA256 = archiveSHA256FromTableHashes(t, hashes)
	z := writeEndbZip(t, m, map[string][]byte{"data/users_v1.jsonl": usersLine})

	// Act + assert.
	_, err := backup.Validate(context.Background(), bytes.NewReader(z), int64(len(z)), "x")
	require.Error(t, err)
	require.True(t, errors.Is(err, backup.ErrUnexpectedRowType), "got %v", err)
}

// tableHashesForManifest collects per-table SHA256 hex strings in registry order for recomputing archive_sha256.
func tableHashesForManifest(m backup.Manifest) []string {
	out := make([]string, 0, len(models.Registry()))
	for _, e := range models.Registry() {
		out = append(out, m.Tables[e.Table].SHA256)
	}
	return out
}

// TestValidate_mediaChecksumMismatch checks media/ bytes against checksums embedded in media.jsonl rows.
func TestValidate_mediaChecksumMismatch(t *testing.T) {
	t.Parallel()

	// Setup: include_media with media.jsonl row checksum not matching media/<id> bytes.
	m := manifestAllEmptyTables(t, 1)
	m.IncludeMedia = true
	mid := ulid.MustParse("01JPDM0SNMKFGCV8W6QC8DZBT9")
	ts := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	sum := sha256.Sum256([]byte("good-payload"))
	med := &models.Media{
		BaseModel:   models.BaseModel{ID: mid, Created: ts, Modified: ts},
		Name:        "m",
		URI:         "x",
		ContentType: "application/octet-stream",
		FileSize:    4,
		Checksum:    sum[:],
	}
	raw, err := json.Marshal(med)
	require.NoError(t, err)
	mediaLine := jsonlLine("media_v1", models.Version, string(raw))
	mediaHash := jsonlRecordHash(mediaLine)
	m.Tables["media_v1"] = backup.TableEntry{Rows: 1, SHA256: mediaHash}
	hashes := tableHashesForManifest(m)
	m.ArchiveSHA256 = archiveSHA256FromTableHashes(t, hashes)

	extra := map[string][]byte{
		"data/media_v1.jsonl":                 mediaLine,
		fmt.Sprintf("media/%s", mid.String()): []byte("bad!"),
	}
	z := writeEndbZip(t, m, extra)

	// Act + assert.
	_, verr := backup.Validate(context.Background(), bytes.NewReader(z), int64(len(z)), "x")
	require.Error(t, verr)
	require.True(t, errors.Is(verr, backup.ErrMediaChecksumMismatch), "got %v", verr)
}

// TestValidate_rowCountMismatch catches manifest row counts that do not match the number of JSONL lines.
func TestValidate_rowCountMismatch(t *testing.T) {
	t.Parallel()

	// Setup: manifest row count disagrees with non-empty line count in data/users.jsonl.
	m := manifestAllEmptyTables(t, 1)
	uid := ulid.MustParse("01JPDM0SNMKFGCV8W6QC8DZBT7")
	ts := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	u := models.User{BaseModel: models.BaseModel{ID: uid, Created: ts, Modified: ts}, Name: "x", Email: "a@b.c"}
	raw, err := json.Marshal(&u)
	require.NoError(t, err)
	line := jsonlLine("users_v1", models.Version, string(raw))
	usersHash := jsonlRecordHash(line)
	m.Tables["users_v1"] = backup.TableEntry{Rows: 2, SHA256: usersHash} // manifest says 2, file has 1
	hashes := tableHashesForManifest(m)
	m.ArchiveSHA256 = archiveSHA256FromTableHashes(t, hashes)
	z := writeEndbZip(t, m, map[string][]byte{"data/users_v1.jsonl": line})

	// Act + assert: row count check errors before deeper row parsing; error must chain ErrRowCountMismatch.
	_, verr := backup.Validate(context.Background(), bytes.NewReader(z), int64(len(z)), "x")
	require.Error(t, verr)
	require.ErrorIs(t, verr, backup.ErrRowCountMismatch)
}

// TestValidate_zipOrderManifestFirst ensures ZIP central directory order does not affect validation:
// production writes manifest last, but readers must not depend on local header order.
func TestValidate_zipOrderManifestFirst(t *testing.T) {
	t.Parallel()

	// Setup: manifest written before data members (opposite of writeEndbZip helper order).
	m := manifestAllEmptyTables(t, 3)
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	mw, err := zw.Create("manifest.json")
	require.NoError(t, err)
	require.NoError(t, json.NewEncoder(mw).Encode(&m))
	for _, e := range models.Registry() {
		w, err := zw.Create(fmt.Sprintf("data/%s.jsonl", e.Table))
		require.NoError(t, err)
		_, err = io.Copy(w, bytes.NewReader(nil))
		require.NoError(t, err)
	}
	require.NoError(t, zw.Close())
	z := buf.Bytes()

	// Act + assert: Validate uses the central directory index only; report must still match manifest.
	rep, err := backup.Validate(context.Background(), bytes.NewReader(z), int64(len(z)), "order")
	require.NoError(t, err)
	assertValidateReportMatchesCoherentManifest(t, m, rep, "order")
}
