package backup

import "errors"

// Typed errors returned by validate and restore paths for operator-visible handling.
var (
	ErrArchiveHashMismatch       = errors.New("backup: archive_sha256 does not match per-table hashes")
	ErrManifestHashMismatch      = errors.New("backup: manifest table hash metadata is internally inconsistent")
	ErrManifestMissingTable      = errors.New("backup: manifest lists a table with no data file in the archive")
	ErrMediaChecksumMismatch     = errors.New("backup: media zip bytes do not match row checksum")
	ErrRowCountMismatch          = errors.New("backup: manifest row count does not match jsonl line count")
	ErrRowVersionMismatch        = errors.New("backup: jsonl row model_version does not match manifest")
	ErrSchemaMismatch            = errors.New("backup: database schema version does not match archive manifest")
	ErrTableHashMismatch         = errors.New("backup: table jsonl bytes do not match manifest hash")
	ErrTranslationNotImplemented = errors.New("backup: v1->v2 translation not implemented")
	ErrUnexpectedEntry           = errors.New("backup: archive contains unexpected zip entry")
	ErrUnexpectedRowType         = errors.New("backup: jsonl row type does not match file table")
	ErrUnknownModelVersion       = errors.New("backup: archive model_version is not supported")
	ErrUnknownTable              = errors.New("backup: row or archive references unknown table")
	ErrUnsupportedBackupVersion  = errors.New("backup: archive backup_version is not supported")
)
