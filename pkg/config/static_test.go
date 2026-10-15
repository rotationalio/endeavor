package config_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
)

func TestStaticConfigValidate(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	// Override the global validConfig with a local testing config.
	validConfig := conftest.Config()

	t.Run("Valid", func(t *testing.T) {
		require.NoError(t, validConfig.Static.Validate(), "valid static config should pass validation")
	})

	t.Run("Invalid", func(t *testing.T) {
		tests := []struct {
			name string
			conf config.StaticConfig
			err  string
		}{
			{
				"root is required",
				config.StaticConfig{
					Serve: true,
					URL:   "/static",
				},
				"invalid configuration: static.root is required but not set",
			},
			{
				"root does not exist",
				config.StaticConfig{
					Serve: true,
					Root:  "/var/lib/www/not-a-directory",
					URL:   "/static",
				},
				"invalid configuration: static.root directory does not exist",
			},
			{
				"url is required",
				config.StaticConfig{
					Serve: true,
					Root:  "../web/static",
				},
				"invalid configuration: static.url is required but not set",
			},
			{
				"url is not a valid URL",
				config.StaticConfig{
					Serve: false,
					Root:  "../web/static",
					URL:   "://not-a-url",
				},
				"invalid configuration: static.url must be a valid URL or an absolute path starting with a slash",
			},
			{
				"url is not an absolute path starting with a slash",
				config.StaticConfig{
					Serve: true,
					Root:  "../web/static",
					URL:   "not-a-slash",
				},
				"invalid configuration: static.url must be a valid URL or an absolute path starting with a slash",
			},
			{
				"url is a remote URL and serve is true",
				config.StaticConfig{
					Serve: true,
					Root:  "../web/static",
					URL:   "https://example.com/static",
				},
				"invalid configuration: static.url cannot use a remote URL if static files are served from the filesystem",
			},
			{
				"url is a absolute URL and serve is false",
				config.StaticConfig{
					Serve: false,
					Root:  "../web/static",
					URL:   "/static",
				},
				"invalid configuration: static.url must be a remote url if static files are not served from the filesystem",
			},
		}

		for _, test := range tests {
			err := test.conf.Validate()
			require.EqualError(t, err, test.err, "expected static config validation error on test case %q", test.name)
		}
	})
}
