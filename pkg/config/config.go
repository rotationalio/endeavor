package config

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rotationalio/confire"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/gimlet"
	"go.rtnl.ai/gimlet/auth/quarterdeck"
	"go.rtnl.ai/gimlet/secure"
	"go.rtnl.ai/x/radish"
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
	DatabaseURL    string            `split_words:"true" default:"bolt:///endeavor.db" desc:"dsn containing backend database configuration"`
	BindAddr       string            `default:":8000" split_words:"true" desc:"the ip address and port to bind the web server on"`
	Origin         string            `default:"http://localhost:8000" desc:"origin (url) of the web ui for creating endpoints and CORS access"`
	AllowOrigins   []string          `split_words:"true" default:"http://localhost:8000,http://localhost:8888" desc:"a list of allowed origins (domains including port) for CORS requests"`
	DocsName       string            `split_words:"true" default:"endeavor" desc:"the display name for the API docs server in the Swagger app"`
	CompassURL     string            `split_words:"true" default:"" desc:"the URL for initiating a compass agent workflow"`
	OrganizationID string            `split_words:"true" default:"endeavor" desc:"a string identifier for the organization that this endeavor instance serves"`
	Tasks          TasksConfig
	Static         StaticConfig
	Auth           AuthConfig
	CSRF           CSRFConfig
	Secure         secure.Config
	Inference      InferenceConfig
	Horizon        HorizonConfig
	Radish         RadishConfig
	MCP            MCPConfig
	Telemetry      TelemetryConfig
	Blobs          blobs.Config
	Compass        CompassConfig
	cookieDomain   string
	processed      bool
}

// StaticConfig specifies the configuration for serving static files either from the
// filesystem or via a CDN.
type StaticConfig struct {
	Serve bool   `default:"true" desc:"if true, static files will be served from the filesystem"`
	Root  string `default:"pkg/web/static" desc:"the root directory for static files"`
	URL   string `default:"/static" desc:"the URL that static files are served from either a relative URL or a URL to a CDN"`
}

// AuthConfig specifies the configuration for authenticating web UI requests
type AuthConfig struct {
	QuarterdeckURL string `split_words:"true" default:"http://localhost:8888" desc:"the base authentication endpoint for quarterdeck"`
	Audience       string `default:"http://localhost:8000" desc:"value for the aud jwt claim"`
	baseURL        *url.URL
}

type CSRFConfig struct {
	CookieTTL time.Duration `split_words:"true" default:"15m" desc:"the duration for which CSRF tokens are valid"`
	Secret    string        `required:"false" desc:"a hexadecimal secret key for signing CSRF tokens; if omitted a random key will be generated"`
}

// InferenceConfig specifies the configuration for the inference client
type InferenceConfig struct {
	EndpointURL string `split_words:"true" default:"http://localhost:8002" desc:"the url of the inference endpoint"`
	APIKey      string `split_words:"true" default:"apikey" desc:"the api key to use for the inference client, if required"`
}

// HorizonConfig specifies the configuration for the horizon server
type HorizonConfig struct {
	RendererCacheSize int `split_words:"true" default:"128" desc:"the size of the renderer cache"`
}

// RadishConfig specifies the configuration for the async task client
type RadishConfig struct {
	Workers   int `split_words:"true" default:"4" desc:"the number of workers to use for the task queue"`
	QueueSize int `split_words:"true" default:"64" desc:"the size of the task queue"`
}

// MCPConfig specifies the configuration for the MCP gateway and related systems
type MCPConfig struct {
	RefreshControllerInterval  time.Duration `split_words:"true" default:"5m" desc:"the interval between checking if MCP integrations require refreshing and if so running the integration refresh task for that specific integration (deafult every 5 minutes)"`
	IntegrationRefreshInterval time.Duration `split_words:"true" default:"60m" desc:"the time interval between refreshing an integration by requesting all of it's MCP server's metadata and listing all capabilities (default every 60 minutes)"`
}

// TasksConfig specifies the configuration for production tasks and loading tasks from a directory
// The loader path should be a directory that contains agent/task.json files for each task
// NOTE: this config is semi-temporary: import/export functionality will change this configuration
// TODO: add config tests for this once finalized
// TODO: refactor to task import globs to find horizon archive files.
type TasksConfig struct {
	EnableLoader bool   `split_words:"true" default:"false" desc:"if true, tasks will be loaded from the specified path"`
	LoaderPath   string `split_words:"true" default:"tasks" desc:"the path to the tasks directory"`
}

// Telemetry is primarily configured via the open telemetry sdk environment variables.
// As such there is no need to specify OTel specific configuration here. This config
// is used primarily to enable/disable telemetry and to set values for custom telemetry.
//
// See: https://opentelemetry.io/docs/specs/otel/configuration/sdk-environment-variables/
// For the environment variables that can be used to configure telemetry.
//
// See Also: https://oneuptime.com/blog/post/2026-02-06-opentelemetry-environment-variables-zero-code/view
// For OpenTelemetry configuration best practices.
type TelemetryConfig struct {
	Enabled     bool   `default:"true" desc:"disable telemetry by setting this environment variable to false"`
	ServiceName string `split_words:"true" env:"OTEL_SERVICE_NAME" desc:"override the default name of the service, used for logging and telemetry"`
	ServiceAddr string `split_words:"true" env:"GIMLET_OTEL_SERVICE_ADDR" desc:"the primary server name if it is known. E.g. the server name directive in an Nginx config. Should include host identifier and port if it is used; empty if not known."`
}

// CompassConfig specifies the configuration for the compass client.
type CompassConfig struct {
	Base    string        `default:"http://127.0.0.1:8000" desc:"the base url of the compass endpoint"`
	Timeout time.Duration `default:"150s" desc:"the timeout for the compass client"`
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

// Returns true if the config has not been correctly processed from the environment.
func (c Config) IsZero() bool {
	return !c.processed
}

// Mark a manually constructed config as processed as long as it is valid.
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
		err = errors.ConfigError(err, errors.InvalidConfig("", "mode", "%q is not a valid gin mode", c.Mode))
	}

	if c.BindAddr == "" {
		err = errors.ConfigError(err, errors.RequiredConfig("", "bindAddr"))
	} else {
		if _, _, perr := net.SplitHostPort(c.BindAddr); perr != nil {
			err = errors.ConfigError(err, errors.InvalidConfig("", "bindAddr", "must be a valid host:port address"))
		}
	}

	if c.Origin == "" {
		err = errors.ConfigError(err, errors.RequiredConfig("", "origin"))
	} else {
		if u, perr := url.Parse(c.Origin); perr != nil || u.Scheme == "" || u.Host == "" || u.Path != "" {
			err = errors.ConfigError(err, errors.InvalidConfig("", "origin", "must be a a complete URL without a trailing slash"))
		}
	}

	if c.CompassURL != "" {
		if u, perr := url.Parse(c.CompassURL); perr != nil || u.Scheme == "" || u.Host == "" || u.Path == "" {
			err = errors.ConfigError(err, errors.InvalidConfig("", "compassURL", "must be a complete URL with a trailing slash"))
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

func (c StaticConfig) Validate() (err error) {
	if c.Serve {
		if c.Root == "" {
			err = errors.ConfigError(err, errors.RequiredConfig("", "staticRoot"))
		} else {
			if _, serr := os.Stat(c.Root); errors.Is(serr, os.ErrNotExist) {
				err = errors.ConfigError(err, errors.InvalidConfig("", "staticRoot", "directory does not exist"))
			}
		}
	}

	if c.URL == "" {
		err = errors.ConfigError(err, errors.RequiredConfig("", "staticURL"))
	} else {
		if strings.Contains(c.URL, "://") {
			if u, perr := url.Parse(c.URL); perr != nil || u.Scheme == "" || u.Host == "" || u.Path == "" {
				err = errors.ConfigError(err, errors.InvalidConfig("", "staticURL", "must be a valid URL or an absolute path starting with a slash"))
			}

			if c.Serve {
				err = errors.ConfigError(err, errors.InvalidConfig("", "staticURL", "cannot use a remote URL if static files are served from the filesystem"))
			}

		} else {
			if !strings.HasPrefix(c.URL, "/") {
				err = errors.ConfigError(err, errors.InvalidConfig("", "staticURL", "must be a valid URL or an absolute path starting with a slash"))
			}

			if !c.Serve {
				err = errors.ConfigError(err, errors.InvalidConfig("", "staticURL", "must be a remote url if static files are not served from the filesystem"))
			}
		}
	}

	return err
}

func (c *AuthConfig) Validate() (err error) {
	if c.QuarterdeckURL == "" {
		err = errors.ConfigError(err, errors.RequiredConfig("auth", "quarterdeckURL"))
	} else {
		var perr error
		if c.baseURL, perr = url.Parse(c.QuarterdeckURL); perr != nil {
			err = errors.ConfigError(err, errors.ConfigParseError("auth", "quarterdeckURL", perr))
		} else {
			if c.baseURL.Host == "" || c.baseURL.Path != "" {
				err = errors.ConfigError(err, errors.InvalidConfig("auth", "quarterdeckURL", "must be a valid URL"))
			}
		}
	}

	if c.Audience == "" {
		err = errors.ConfigError(err, errors.RequiredConfig("auth", "audience"))
	} else {
		if audURL, perr := url.Parse(c.Audience); perr != nil || audURL.Host == "" {
			err = errors.ConfigError(err, errors.InvalidConfig("auth", "audience", "must be a valid URL"))
		}
	}

	return err
}

func (c AuthConfig) ProxyURL() *url.URL {
	// This will only happen if the config is invalid; but will cause a 503 error
	// to be returned by the proxy rather than a panic.
	if c.baseURL == nil {
		return nil
	}

	// Create the Proxy URL to allow Quarterdeck to handle authentication requests.
	return &url.URL{
		Scheme: c.baseURL.Scheme,
		Host:   c.baseURL.Host,
	}
}

func (c AuthConfig) ConfigURL() string {
	return c.baseURL.ResolveReference(&url.URL{
		Path: "/.well-known/openid-configuration",
	}).String()
}

func (c AuthConfig) PrepareLoginURL() *url.URL {
	return c.baseURL.ResolveReference(&url.URL{
		Path: "/v1/login",
	})
}

func (c AuthConfig) LogoutURL() string {
	return c.baseURL.ResolveReference(&url.URL{
		Path: "/logout",
	}).String()
}

func (c AuthConfig) ProbeURL() string {
	return c.baseURL.ResolveReference(&url.URL{
		Path: "/readyz",
	}).String()
}

func (c AuthConfig) Options() (opts []quarterdeck.Option) {
	loginURL, _ := url.Parse(c.Audience)
	endpoint := loginURL.ResolveReference(&url.URL{
		Path: "/login",
	})

	return []quarterdeck.Option{
		quarterdeck.WithLoginURL(*endpoint),
		quarterdeck.NoSync(),
		quarterdeck.NoRun(),
	}
}

func (c CSRFConfig) Validate() (err error) {
	if c.CookieTTL <= 0 {
		err = errors.ConfigError(err, errors.RequiredConfig("csrf", "cookieTTL"))
	}

	if c.Secret != "" {
		if _, perr := hex.DecodeString(c.Secret); perr != nil {
			err = errors.ConfigError(err, errors.ConfigParseError("csrf", "secret", perr))
		}
	}

	return err
}

func (c CSRFConfig) GetSecret() []byte {
	var secret []byte
	if c.Secret != "" {
		secret, _ = hex.DecodeString(c.Secret)
	} else {
		secret = make([]byte, 65)
		rand.Read(secret)
	}
	return secret
}

func (c InferenceConfig) Validate() (err error) {
	if c.EndpointURL == "" {
		err = errors.ConfigError(err, errors.RequiredConfig("inference", "endpointURL"))
	}

	return err
}

func (c HorizonConfig) Validate() (err error) {
	if c.RendererCacheSize < 1 {
		err = errors.ConfigError(err, errors.InvalidConfig("horizon", "rendererCacheSize", "must be greater than 0"))
	}
	return err
}

func (c RadishConfig) Validate() (err error) {
	if c.Workers < 1 {
		err = errors.ConfigError(err, errors.InvalidConfig("radish", "workers", "must be greater than 0"))
	}

	if c.QueueSize < 0 {
		err = errors.ConfigError(err, errors.InvalidConfig("radish", "queueSize", "must be greater than or equal to 0"))
	}

	return err
}

func (c RadishConfig) Options() (opts []radish.Option) {
	opts = append(opts, radish.WithWorkers(c.Workers))
	opts = append(opts, radish.WithQueueSize(c.QueueSize))
	return opts
}

func (c MCPConfig) Validate() (err error) {
	// Refresh controller interval cannot be less than 1 minute
	if c.RefreshControllerInterval < 1*time.Minute {
		err = errors.ConfigError(err, errors.InvalidConfig("mcp", "refreshControllerInterval", "cannot be less than 1 minute"))
	}

	// Integration refresh interval cannot be less than 1 second
	if c.IntegrationRefreshInterval < 1*time.Second {
		err = errors.ConfigError(err, errors.InvalidConfig("mcp", "integrationRefreshInterval", "cannot be less than 1 second"))
	}

	return err
}

func (c CompassConfig) Validate() (err error) {
	if c.Base == "" {
		err = errors.ConfigError(err, errors.RequiredConfig("compass", "baseURL"))
	}

	if c.GetTimeout() <= 0 {
		err = errors.ConfigError(err, errors.InvalidConfig("compass", "timeout", "must be greater than 0"))
	}

	return err
}

func (c CompassConfig) GetTimeout() time.Duration {
	return c.Timeout
}
