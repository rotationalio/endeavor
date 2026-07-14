package backup

import (
	"archive/zip"
	"fmt"
	"io"
	"time"
)

// SupportedBackupVersion is the only manifest backup_version this toolchain accepts.
const SupportedBackupVersion = "1"

// Manifest is the archive index written as manifest.json inside every .endb.zip file.
type Manifest struct {
	BackupVersion   string                `json:"backup_version"`
	ModelVersion    string                `json:"model_version"`
	SchemaVersion   int                   `json:"schema_version"`
	EndeavorVersion string                `json:"endeavor_version"`
	GitCommit       string                `json:"git_commit,omitempty"`
	BuildDate       string                `json:"build_date,omitempty"`
	CreatedAt       time.Time             `json:"created_at"`
	Hostname        string                `json:"hostname"`
	SourceDSN       string                `json:"source_dsn"`
	IncludeMedia    bool                  `json:"include_media"`
	Tables          map[string]TableEntry `json:"tables"`
	ArchiveSHA256   string                `json:"archive_sha256"`
}

// TableEntry records row counts and content hashes for one table inside the archive.
type TableEntry struct {
	Rows   int    `json:"rows"`
	SHA256 string `json:"sha256"`
}

// ReadManifestFromArchive opens the ZIP at ra/size and decodes the first manifest.json entry.
// Callers use it for lightweight metadata (for example include_media) before a full [Validate] or [RestorerV2.Run].
func ReadManifestFromArchive(ra io.ReaderAt, size int64) (*Manifest, error) {
	zr, err := zip.NewReader(ra, size)
	if err != nil {
		return nil, err
	}
	return ReadManifestFromZip(zr)
}

// ReadManifestFromZip returns the first manifest.json member in the archive (zr).
// This is the same lookup used after [zip.NewReader] in [RestorerV2.Run].
func ReadManifestFromZip(zr *zip.Reader) (*Manifest, error) {
	for _, f := range zr.File {
		if f.Name == "manifest.json" {
			var m Manifest
			if err := readJSONZipFile(f, &m); err != nil {
				return nil, err
			}
			return &m, nil
		}
	}
	return nil, fmt.Errorf("backup: missing manifest.json")
}
