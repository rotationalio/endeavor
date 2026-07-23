package config

import (
	"time"

	"go.rtnl.ai/radish"
	"go.rtnl.ai/radish/backoff"
)

// DaikonConfig embeds [radish.Config] for Endeavor's background task queue.
// Tunables are loaded from Radish environment variables via [LoadDaikonConfig].
//
// When [radish.Config.ManagedDB] is true, callers must set [radish.Config.Conn]
// before [daikon.Init]. When false, [radish.Config.DatabaseURL] selects the broker.
type DaikonConfig struct {
	radish.Config
}

// LoadDaikonConfig loads Radish settings from RADISH_* environment variables.
func LoadDaikonConfig() (DaikonConfig, error) {
	cfg, err := radish.LoadConfig()
	return DaikonConfig{Config: cfg}, err
}

// MockDaikonConfig returns an unmanaged [DaikonConfig] backed by an in-memory
// sqlite broker for tests.
func MockDaikonConfig() DaikonConfig {
	return DaikonConfig{Config: radish.Config{
		DatabaseURL:    "sqlite3:///:memory:?cache=shared",
		NumWorkers:     1,
		TaskRetries:    3,
		TaskTimeout:    60 * time.Second,
		PollInterval:   5 * time.Second,
		PollJitter:     125 * time.Millisecond,
		Retention:      24 * time.Hour,
		VacuumInterval: 0,
		Backoff: backoff.Config{
			Policy: backoff.PolicyConstant,
			Delay:  10 * time.Millisecond,
		},
	}}
}
