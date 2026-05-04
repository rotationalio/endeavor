package config

import (
	"context"
	"log/slog"
	"net"
	"net/url"
	"sync"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/confire"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/gimlet"
	"go.rtnl.ai/gimlet/secure"
	"go.rtnl.ai/x/rlog"
)

// All environment variables will have this prefix unless otherwise defined in struct
// tags. For example, the conf.LogLevel environment variable will be ENDEAVOR_LOG_LEVEL
// because of this prefix and the split_words struct tag in the conf below.
const Prefix = "endeavor"

// Config contains all of the configuration parameters for the Endeavor server which
// are loaded from the environment and should be validated before use.
type Config struct {
	Maintenance    bool              `default:"false" desc:"if true, the server will start in maintenance mode"`
	Mode           string            `default:"release" desc:"specify the mode of the server (release, debug, testing)"`
	LogLevel       rlog.LevelDecoder `split_words:"true" default:"info" desc:"specify the verbosity of logging (trace, debug, info, warn, error, fatal, or panic)"`
	ConsoleLog     bool              `split_words:"true" default:"false" desc:"if true logs human readable text output instead of json"`
	BindAddr       string            `default:":8000" split_words:"true" desc:"the ip address and port to bind the web server on"`
	Origin         string            `default:"http://localhost:8000" desc:"origin (url) of the web ui for creating endpoints and CORS access"`
	AllowOrigins   []string          `split_words:"true" default:"http://localhost:8000,http://localhost:8888" desc:"a list of allowed origins (domains including port) for CORS requests"`
	DocsName       string            `split_words:"true" default:"endeavor" desc:"the display name for the API docs server in the Swagger app"`
	CompassURL     string            `split_words:"true" default:"" desc:"the URL for initiating a compass agent workflow"` // TODO: remove when compass is integrated into endeavor.
	OrganizationID string            `split_words:"true" default:"endeavor" desc:"a string identifier for the organization that this endeavor instance serves"`
	DatabaseURL    string            `split_words:"true" default:"bolt:///endeavor.db" desc:"dsn containing backend database configuration"`
	Blobs          blobs.Config
	Static         StaticConfig
	Auth           AuthConfig
	CSRF           CSRFConfig
	Secure         secure.Config
	Inference      InferenceConfig
	Horizon        HorizonConfig
	MCP            MCPConfig
	Tasks          TasksConfig
	Compass        CompassConfig
	Radish         RadishConfig
	Telemetry      TelemetryConfig
	Backup         BackupConfig
	cookieDomain   string
	processed      bool
}

var (
	mu   sync.Mutex
	load sync.Once
	conf Config
)

// Get the global configuration instance; the first time this is called a new config
// will be created from the environment and cached; returned on demand thereafter.
func Get() Config {
	load.Do(func() {
		mu.Lock()
		defer mu.Unlock()
		if conf.IsZero() {
			var err error
			if conf, err = New(); err != nil {
				rlog.FatalAttrs(context.Background(), "could not load configuration", slog.Any("err", err))
			}
		}
	})
	return conf
}

// Set the global configuration instance; this is used to save a specific global
// configuration; e.g. for mocking during tests. Right now this is called by the server
// when it's created to ensure the server configuration is the global configuration.
func Set(c Config) {
	mu.Lock()
	conf = c
	mu.Unlock()
}

// Create a new config, processing environment variables and validating the config.
func New() (conf Config, err error) {
	if err = confire.Process(Prefix, &conf); err != nil {
		return Config{}, err
	}

	conf.processed = true
	return conf, nil
}

// Returns true if the config has not been correctly processed from the environment
// and validated. For tests, use Mark() to validate and mark the config as processed.
func (c Config) IsZero() bool {
	return !c.processed
}

// Mark a manually constructed config as processed as long as it is valid.
// NOTE: this is used for testing and is generally not used in production since in
// production configs are loaded from the environment and marked as processed.
func (c Config) Mark() (_ Config, err error) {
	if err = c.Validate(); err != nil {
		return c, err
	}

	if err = c.Static.Validate(); err != nil {
		return c, err
	}

	if err = c.Auth.Validate(); err != nil {
		return c, err
	}

	if err = c.CSRF.Validate(); err != nil {
		return c, err
	}

	if err = c.Inference.Validate(); err != nil {
		return c, err
	}

	if err = c.Radish.Validate(); err != nil {
		return c, err
	}

	if err = c.MCP.Validate(); err != nil {
		return c, err
	}

	if err = c.Blobs.Validate(); err != nil {
		return c, err
	}

	if err = c.Compass.Validate(); err != nil {
		return c, err
	}

	c.processed = true
	return c, nil
}

// Custom validations are added here, particularly validations that require one or more
// fields to be processed before the validation occurs.
// NOTE: ensure that all nested config validation methods are called here.
func (c Config) Validate() (err error) {
	if c.Mode != gin.ReleaseMode && c.Mode != gin.DebugMode && c.Mode != gin.TestMode {
		err = confire.Join(err, confire.Invalid("", "mode", "must be one of: release, debug, test"))
	}

	if c.BindAddr == "" {
		err = confire.Join(err, confire.Required("", "bindAddr"))
	} else {
		if _, _, perr := net.SplitHostPort(c.BindAddr); perr != nil {
			err = confire.Join(err, confire.Invalid("", "bindAddr", "must be a valid host:port address"))
		}
	}

	if c.Origin == "" {
		err = confire.Join(err, confire.Required("", "origin"))
	} else {
		if u, perr := url.Parse(c.Origin); perr != nil || u.Scheme == "" || u.Host == "" || u.Path != "" {
			err = confire.Join(err, confire.Invalid("", "origin", "must be a a complete URL without a trailing slash"))
		}
	}

	if c.CompassURL != "" {
		if u, perr := url.Parse(c.CompassURL); perr != nil || u.Scheme == "" || u.Host == "" || u.Path == "" {
			err = confire.Join(err, confire.Invalid("", "compassURL", "must be a complete URL with a trailing slash"))
		}
	}

	return err
}

func (c Config) GetLogLevel() slog.Level {
	return c.LogLevel.Level()
}

// Caches and returns the cookie domain for the origin for Endeavor-specific cookies.
func (c *Config) CookieDomain() string {
	if c.cookieDomain == "" {
		c.cookieDomain = gimlet.CookieDomain(c.Origin)
	}
	return c.cookieDomain
}

// CookieDomains returns the list of cookie domains extracted from allow origins.
func (c Config) CookieDomains() []string {
	domains := make([]string, 0, len(c.AllowOrigins))
	domains = append(domains, c.AllowOrigins...)
	return gimlet.CookieDomains(domains...)
}
