package config

import (
	"context"
	"log/slog"
	"time"

	"go.rtnl.ai/radish"
	"go.rtnl.ai/radish/backoff"
	"go.rtnl.ai/x/rlog"
)

// DaikonConfig embeds [radish.Config] for Endeavor's background task queue.
// Tunables are loaded from Radish environment variables via [LoadDaikonConfig].
//
// When [radish.Config.ManagedDB] is true, callers must set [radish.Config.Conn]
// before [daikon.Init]. When false, [radish.Config.DatabaseURL] selects the broker.
type DaikonConfig struct {
	radish.Config
}

// TaskTimeoutMargin is the execution time reserved after the configured
// inference timeout for worker-side finalization.
const TaskTimeoutMargin = 5 * time.Second

// EnsureMinTimeout returns the configured task timeout unless it is shorter
// than the largest supplied timeout plus the execution margin.
func EnsureMinTimeout(taskTimeout time.Duration, timeouts ...time.Duration) time.Duration {
	var maximum time.Duration
	for _, timeout := range timeouts {
		if timeout > maximum {
			maximum = timeout
		}
	}

	if maximum <= 0 {
		return taskTimeout
	}

	minimum := maximum + TaskTimeoutMargin
	if taskTimeout < minimum {
		rlog.DebugAttrs(context.Background(), "configured task timeout is too short; using calculated minimum task timeout", slog.Duration("taskTimeout", taskTimeout), slog.Duration("minimum", minimum))
		return minimum
	}
	return taskTimeout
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
		CleanupTimeout: 5 * time.Second,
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
