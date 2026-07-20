package config_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAuthConfigValidate(t *testing.T) {
	// Create a valid test case and test it.
	t.Run("Valid", func(t *testing.T) {
		conf := validConfig.Auth
		require.NoError(t, conf.Validate(), "valid auth config should pass validation")
	})

	// Create a list of auth configs where only one field is invalid and test the error case is correct.
	t.Run("QuarterdeckURL", func(t *testing.T) {
		invalid := validConfig.Auth
		invalid.QuarterdeckURL = ""
		err := invalid.Validate()
		assertFieldError(t, "client.quarterdeckURL", err)

		invalid = validConfig.Auth
		invalid.QuarterdeckURL = "not-a-uri"
		err = invalid.Validate()
		assertFieldError(t, "client.quarterdeckURL", err)
	})

	t.Run("Audience", func(t *testing.T) {
		invalid := validConfig.Auth
		invalid.Audience = ""
		err := invalid.Validate()
		assertFieldError(t, "client.audience", err)

		invalid = validConfig.Auth
		invalid.Audience = "not-a-uri"
		err = invalid.Validate()
		assertFieldError(t, "client.audience", err)
	})
}

func TestAuthURLs(t *testing.T) {
	conf := validConfig.Auth
	require.NoError(t, conf.Validate(), "valid auth config should pass validation")

	t.Run("Config", func(t *testing.T) {
		// Test AuthConfig.ConfigURL()
		require.Equal(t, "https://client.example.com/.well-known/openid-configuration", conf.ConfigURL(), "AuthConfig.ConfigURL() should return the expected URL")
	})

	t.Run("LoginURL", func(t *testing.T) {
		// Test AuthConfig.ConfigURL()
		require.Equal(t, "https://client.example.com/v1/login", conf.PrepareLoginURL().String(), "AuthConfig.PrepareLoginURL() should return the expected URL")
	})

	t.Run("LogoutURL", func(t *testing.T) {
		// Test AuthConfig.ConfigURL()
		require.Equal(t, "https://client.example.com/logout", conf.LogoutURL(), "AuthConfig.LogoutURL() should return the expected URL")
	})
}
