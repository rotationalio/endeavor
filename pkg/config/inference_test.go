package config_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
)

func TestInferenceConfigValidate(t *testing.T) {
	// Override the global validConfig with a local testing config.
	validConfig := conftest.Config()

	// Create a valid test case and test it.
	t.Run("Valid", func(t *testing.T) {
		conf := validConfig.Inference
		require.NoError(t, conf.Validate(), "valid inference config should pass validation")
	})

	// Create a list of Inference configs where only one field is invalid and test the error case is correct.
	t.Run("EndpointURL", func(t *testing.T) {
		invalid := validConfig.Inference
		invalid.EndpointURL = ""
		err := invalid.Validate()
		assertFieldError(t, "inference.endpointURL", err)
	})
}
