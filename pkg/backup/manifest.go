package backup

import "time"

// SupportedFormatVersion is the only archive format version this toolchain accepts.
const SupportedFormatVersion = "1"

// Manifest is the archive index written as manifest.json inside every .endb.zip file.
type Manifest struct {
	FormatVersion   string                `json:"format_version"`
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
