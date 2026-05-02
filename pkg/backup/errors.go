package backup

import "errors"

// Typed errors returned by validate and restore paths for operator-visible handling.
var (
	ErrSchemaMismatch           = errors.New("backup: database schema version does not match archive manifest")
	ErrUnknownModelVersion      = errors.New("backup: archive model_version is not supported")
	ErrTargetNotEmpty           = errors.New("backup: target database is not empty for require-empty restore")
	ErrUnknownTable             = errors.New("backup: row or archive references unknown table")
	ErrManifestHashMismatch     = errors.New("backup: manifest table hash metadata is internally inconsistent")
	ErrTableHashMismatch        = errors.New("backup: table jsonl bytes do not match manifest hash")
	ErrArchiveHashMismatch      = errors.New("backup: archive_sha256 does not match per-table hashes")
	ErrManifestMissingTable     = errors.New("backup: manifest lists a table with no data file in the archive")
	ErrUnexpectedEntry          = errors.New("backup: archive contains unexpected zip entry")
	ErrRowVersionMismatch       = errors.New("backup: jsonl row model_version does not match manifest")
	ErrUnexpectedRowType        = errors.New("backup: jsonl row type does not match file table")
	ErrUnsupportedFormatVersion = errors.New("backup: archive format_version is not supported")
	ErrMediaChecksumMismatch    = errors.New("backup: media zip bytes do not match row checksum")
	ErrRowCountMismatch         = errors.New("backup: manifest row count does not match jsonl line count")
)
