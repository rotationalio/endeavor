package config

import (
	"log/slog"
	"net"
	"net/url"
	"reflect"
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
	DatabaseURL    string            `split_words:"true" default:"postgres://localhost:5432/endeavor" desc:"dsn containing backend database configuration"`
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
	cookieDomain   string
	processed      bool
}

// New creates a new Config instance and loads the configuration from the environment,
// validating the configuration and returning an error if the configuration is invalid
// or could not be parsed from environment variables.
//
// NOTE: New should only be used for testing, for module access to the config use Get().
func New() (conf *Config, err error) {
	// NOTE: confire.Process calls Validate() internally.
	conf = &Config{}
	if err = confire.Process(Prefix, conf); err != nil {
		return nil, err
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
	// Root validations for [Config] itself (cross-field rules on scalars, URLs, etc.).
	err = confire.Join(err, c.Validate())

	// For each exported field on Config, call Validate when that field's type
	// implements "Validate() error". New nested configs only need a Validate
	// method with that signature; nothing to register here.
	validateIface := reflect.TypeOf((*interface {
		Validate() error
	})(nil)).Elem()
	cv := reflect.ValueOf(&c).Elem()
	for i := 0; i < cv.NumField(); i++ {
		sf := cv.Type().Field(i)
		if !sf.IsExported() {
			continue // skip unexported fields
		}
		fv := cv.Field(i)
		if (fv.Kind() == reflect.Interface || fv.Kind() == reflect.Pointer) && fv.IsNil() {
			continue // skip nil interfaces and pointers
		}
		if fv.CanInterface() && fv.Type().Implements(validateIface) {
			err = confire.Join(err, fv.Interface().(interface {
				Validate() error
			}).Validate())
			continue // the nested config implements "Validate() error"
		}
		if fv.CanAddr() && fv.Addr().Type().Implements(validateIface) {
			err = confire.Join(err, fv.Addr().Interface().(interface {
				Validate() error
			}).Validate()) // the nested config implements "Validate() error" with pointer receiver
		}
	}

	if err != nil {
		return c, err
	}

	c.processed = true
	return c, nil
}

// Custom validations are added here, particularly validations that require one or more
// fields to be processed before the validation occurs.
// NOTE: This method only validates the config itself and nested configs are
// validated by [Config.Mark].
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

//============================================================================
// Config Package Management
//============================================================================

var (
	mu   sync.RWMutex
	err  error // only written by New() inside Get's sync.Once, and cleared on successful Set
	load sync.Once
	conf *Config
)

func Get() (Config, error) {
	load.Do(func() {
		mu.Lock()
		defer mu.Unlock()

		if conf == nil {
			conf, err = New()
		}
	})
	mu.RLock()
	defer mu.RUnlock()
	if conf != nil {
		return *conf, err
	}
	return Config{}, err
}

func MustGet() Config {
	conf, err := Get()
	if err != nil {
		panic(err)
	}
	return conf
}

func Set(c Config) error {
	mu.Lock()
	defer mu.Unlock()

	// Use a name other than err for Mark so err = nil below clears package err (see var block).
	marked, e := c.Mark()
	if e != nil {
		return e
	}
	conf = &marked
	err = nil
	return nil
}

func Reset() {
	mu.Lock()
	defer mu.Unlock()
	conf = nil
	err = nil
	load = sync.Once{}
}
