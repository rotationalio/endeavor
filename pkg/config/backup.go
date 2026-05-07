package config

// BackupConfig gates optional backup-related HTTP endpoints.
type BackupConfig struct {
	EnableAPI bool `split_words:"true" default:"false" desc:"when true, registers authenticated GET /v1/backup on the API"`
}
