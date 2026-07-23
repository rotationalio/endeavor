package config

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/radish"
	"go.rtnl.ai/x/dsn"
)

// DaikonConfig embeds [radish.Config] for Endeavor's background task queue.
// Tunables are loaded from Radish environment variables via [LoadDaikonConfig].
// Connection settings are applied at runtime by [DaikonConfig.RadishConfig].
type DaikonConfig struct {
	radish.Config
}

// LoadDaikonConfig loads Radish settings from RADISH_* environment variables.
func LoadDaikonConfig() (DaikonConfig, error) {
	cfg, err := radish.LoadConfig()
	return DaikonConfig{Config: cfg}, err
}

// RadishConfig returns a managed-mode [radish.Config] using conn. conn must be non-nil.
func (c DaikonConfig) RadishConfig(conn *sql.DB) (radish.Config, error) {
	if conn == nil {
		return radish.Config{}, errors.ErrNoDatabase
	}
	cfg := c.Config
	cfg.ManagedDB = true
	cfg.Conn = conn
	cfg.DatabaseURL = ""
	return cfg, cfg.Validate()
}

// MockDaikonConfig returns a [DaikonConfig] suitable for tests with [daikon.Init] when store is nil.
func MockDaikonConfig() DaikonConfig {
	return DaikonConfig{Config: radish.Config{
		DatabaseURL:    "mock:///",
		NumWorkers:     1,
		TaskRetries:    3,
		TaskTimeout:    60 * time.Second,
		PollInterval:   5 * time.Second,
		PollJitter:     125 * time.Millisecond,
		Retention:      24 * time.Hour,
		VacuumInterval: 0,
	}}
}

// IsMock reports whether [DaikonConfig] targets the in-memory mock Radish broker.
func (c DaikonConfig) IsMock() bool {
	uri, err := dsn.Parse(c.DatabaseURL)
	return err == nil && uri.Provider == dsn.Mock
}
