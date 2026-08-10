package config

import (
	"fmt"
	"time"

	"go.rtnl.ai/confire"
	hconfig "go.rtnl.ai/endeavor/pkg/horizon/client/config"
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

// Validate validates the embedded Radish configuration and Endeavor-specific
// constraints that depend on other components.
func (c DaikonConfig) Validate() error {
	err := c.Config.Validate()
	if timeoutErr := EnsureMinRadishTimeout(c.TaskTimeout, hconfig.DefaultTimeout); timeoutErr != nil {
		err = confire.Join(err, confire.Invalid("radish", "task_timeout", timeoutErr.Error()))
	}
	return err
}

// EnsureMinRadishTimeout returns an error if the configured task timeout is too short
// for any of the supplied operation timeouts.
func EnsureMinRadishTimeout(taskTimeout time.Duration, timeouts ...time.Duration) error {
	var minimum time.Duration
	for _, timeout := range timeouts {
		if timeout > minimum {
			minimum = timeout
		}
	}
	if minimum <= 0 {
		return nil
	}
	if taskTimeout < minimum {
		return fmt.Errorf("task timeout %s is too short; minimum is %s", taskTimeout, minimum)
	}
	return nil
}

// LoadDaikonConfig loads Radish settings from RADISH_* environment variables.
func LoadDaikonConfig() (DaikonConfig, error) {
	cfg, err := radish.LoadConfig()
	if err != nil {
		return DaikonConfig{Config: cfg}, err
	}

	daikonCfg := DaikonConfig{Config: cfg}
	return daikonCfg, daikonCfg.Validate()
}

// MockDaikonConfig returns an unmanaged [DaikonConfig] backed by an in-memory
// sqlite broker for tests.
func MockDaikonConfig() DaikonConfig {
	return DaikonConfig{Config: radish.Config{
		DatabaseURL: "sqlite3:///:memory:?cache=shared",
		NumWorkers:  1,
		TaskRetries: 3,
		// Horizon generation tasks require at least 128 seconds.
		TaskTimeout:    128 * time.Second,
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
