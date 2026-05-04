package conftest

import (
	"fmt"
	"path/filepath"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/gimlet/auth/authtest"
	"go.rtnl.ai/gimlet/secure"
)

// Returns an unmarked, unprocessed config that should be valid for testing purposes.
func Unmarked() config.Config {
	return config.Config{
		Mode:         gin.TestMode,
		BindAddr:     ":8080",
		Origin:       "http://localhost:8080",
		AllowOrigins: []string{"http://localhost:8080"},
		DatabaseURL:  "mock:///",
		Static: config.StaticConfig{
			Serve: true,
			Root:  StaticDir(),
			URL:   "/static",
		},
		Auth: config.AuthConfig{
			QuarterdeckURL: "http://localhost:8888",
			Audience:       authtest.Audience,
		},
		CSRF: config.CSRFConfig{
			CookieTTL: 15 * time.Minute,
			Secret:    "",
		},
		Secure: secure.Config{
			ContentTypeNosniff:      false,
			CrossOriginOpenerPolicy: "noopener-allow-popups",
			ReferrerPolicy:          "same-origin",
			ContentSecurityPolicy: secure.CSPDirectives{
				DefaultSrc: []string{"http:"},
			},
		},
		Inference: config.InferenceConfig{
			EndpointURL: "mock://",
			APIKey:      "apikey",
		},
		Horizon: config.HorizonConfig{
			RendererCacheSize: 4,
		},
		Compass: config.CompassConfig{
			Base:    "http://localhost:8080/",
			Timeout: 150 * time.Second,
		},
		Radish: config.RadishConfig{
			Workers:   1,
			QueueSize: 0,
		},
		MCP: config.MCPConfig{
			RefreshControllerInterval:  time.Minute,
			IntegrationRefreshInterval: time.Second,
		},
		Blobs: blobs.Config{
			URI: "file:///tmp/blobs",
		},
	}
}

// Returns a minimal, valid config for testing purposes. Where required configuration
// not set using testing values, the defaults from the config definition are used.
// As possible, mock configuration values are used such as mock database stores, etc.
//
// NOTE: this config is not suitable for production use and should only be used for testing.
func Config() config.Config {
	// Mark the config as processed to ensure it is valid for testing purposes.
	var (
		conf config.Config
		err  error
	)

	if conf, err = Unmarked().Mark(); err != nil {
		panic(fmt.Errorf("could not mark conftest config: %w", err))
	}
	return conf
}

func StaticDir() string {
	_, filename, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(filename), "../../web/static")
}
