package config_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/x/radish"
)

func TestRadishConfigValidate(t *testing.T) {
	// Override the global validConfig with a local testing config.
	validConfig := conftest.Config()

	// Create a valid test case and test it.
	t.Run("Valid", func(t *testing.T) {
		conf := validConfig.Radish
		require.NoError(t, conf.Validate(), "valid radish config should pass validation")
	})

	// Create a list of Radish configs where only one field is invalid and test the error case is correct.
	t.Run("Workers", func(t *testing.T) {
		invalid := validConfig.Radish
		invalid.Workers = 0
		err := invalid.Validate()
		assertFieldError(t, "radish.workers", err)

		invalid = validConfig.Radish
		invalid.Workers = -1
		err = invalid.Validate()
		assertFieldError(t, "radish.workers", err)
	})

	t.Run("QueueSize", func(t *testing.T) {
		invalid := validConfig.Radish
		invalid.QueueSize = -1
		err := invalid.Validate()
		assertFieldError(t, "radish.queueSize", err)
	})
}

func TestRadishOptions(t *testing.T) {
	// Test creating a Radish manager from the config options
	t.Run("Options", func(t *testing.T) {
		conf := validConfig.Radish
		opts := conf.Options()
		require.Len(t, opts, 2, "expected two options to be returned from RadishConfig.Options()")

		manager, err := radish.New(opts...)
		require.NoError(t, err, "should be able to create a Radish manager from the config options")
		require.NotNil(t, manager, "expected a non-nil Radish manager from the config options")
	})
}
