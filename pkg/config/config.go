package config

import (
	"errors"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rotationalio/confire"
	"github.com/rs/zerolog"
	"go.rtnl.ai/x/radish"
)

// All environment variables will have this prefix unless otherwise defined in struct
// tags. For example, the conf.LogLevel environment variable will be ENDEAVOR_LOG_LEVEL
// because of this prefix and the split_words struct tag in the conf below.
const Prefix = "endeavor"

// Config contains all of the configuration parameters for the Endeavor server which
// are loaded from the environment and should be validated before use.
type Config struct {
	Maintenance  bool            `default:"false" desc:"if true, the server will start in maintenance mode"`
	Mode         string          `default:"release" desc:"specify the mode of the server (release, debug, testing)"`
	LogLevel     zerolog.Level   `split_words:"true" default:"info" desc:"specify the verbosity of logging (trace, debug, info, warn, error, fatal panic)"`
	ConsoleLog   bool            `split_words:"true" default:"false" desc:"if true logs colorized human readable output instead of json"`
	DatabaseURL  string          `split_words:"true" default:"sqlite3:///endeavor.db" desc:"dsn containing backend database configuration"`
	DocumentsURL string          `split_words:"true" default:"clover:///documents.db" desc:"dsn containing backend database configuration for documents"`
	Web          WebConfig       `desc:"configuration for the web server"`
	Inference    InferenceConfig `split_words:"true" desc:"configuration for the inference client"`
	Radish       RadishConfig    `split_words:"true" desc:"configuration for the radish async task client"`
	processed    bool
}

// WebConfig specifies the configuration for the web UI, which can be run independently
// of the API server.
type WebConfig struct {
	Maintenance bool       `env:"ENDEAVOR_MAINTENANCE" desc:"if true sets the web UI to maintenance mode; inherited from parent"`
	Enabled     bool       `default:"true" desc:"if false, the web UI server will not be run"`
	APIEnabled  bool       `default:"true" split_words:"true" desc:"if false, the API server will return unavailable when accessed; subordinate to the enabled flag"`
	UIEnabled   bool       `default:"true" split_words:"true" desc:"if false, the UI server will return unavailable when accessed; subordinate to the enabled flag"`
	BindAddr    string     `default:":8000" split_words:"true" desc:"the ip address and port to bind the web server on"`
	Origin      string     `default:"http://localhost:8000" desc:"origin (url) of the web ui for creating endpoints and CORS access"`
	Auth        AuthConfig `split_words:"true" desc:"configuration for authenticating web UI requests"`
	DocsName    string     `split_words:"true" desc:"the display name for the API docs server in the Swagger app"`
}

// AuthConfig specifies the configuration for authenticating web UI requests
type AuthConfig struct {
	Keys            map[string]string `required:"false" desc:"optional static key configuration as a map of keyID to path on disk"`
	Audience        string            `default:"http://localhost:8000" desc:"value for the aud jwt claim"`
	Issuer          string            `default:"http://localhost:8000" desc:"value for the iss jwt claim"`
	CookieDomain    string            `split_words:"true" default:"localhost" desc:"limit cookies to the specified domain (exclude port)"`
	AccessTokenTTL  time.Duration     `split_words:"true" default:"1h" desc:"the amount of time before an access token expires"`
	RefreshTokenTTL time.Duration     `split_words:"true" default:"2h" desc:"the amount of time before a refresh token expires"`
	TokenOverlap    time.Duration     `split_words:"true" default:"-15m" desc:"the amount of overlap between the access and refresh token"`
}

// InferenceConfig specifies the configuration for the inference client
type InferenceConfig struct {
	EndpointURL string `split_words:"true" default:"http://localhost:8002" desc:"the url of the inference endpoint"`
	APIKey      string `split_words:"true" default:"apikey" desc:"the api key to use for the inference client, if required"`
}

// RadishConfig specifies the configuration for the async task client
type RadishConfig struct {
	Workers   int `split_words:"true" default:"4" desc:"the number of workers to use for the task queue"`
	QueueSize int `split_words:"true" default:"64" desc:"the size of the task queue"`
}

// TaskConfig specifies the configuration for the asynchronous task queue
type TaskConfig struct {
	AppName      string        `split_words:"true" default:"launchpad" desc:"the name of the downstream application consuming the task queue"`
	BrokerURL    string        `split_words:"true" default:"amqp://launchpad:launchpad@localhost:5672" desc:"the url of the inference broker"`
	BackendURL   string        `split_words:"true" default:"amqp://launchpad:launchpad@localhost:5672" desc:"the url of the inference backend"`
	NumWorkers   int           `split_words:"true" default:"1" desc:"the number of workers to start for the task queue"`
	TaskInterval time.Duration `split_words:"true" default:"10s" desc:"the interval to poll for task results"`
}

func New() (conf Config, err error) {
	if err = confire.Process(Prefix, &conf); err != nil {
		return Config{}, err
	}

	if err = conf.Validate(); err != nil {
		return Config{}, err
	}

	conf.processed = true
	return conf, nil
}

// Returns true if the config has not been correctly processed from the environment.
func (c Config) IsZero() bool {
	return !c.processed
}

// Custom validations are added here, particularly validations that require one or more
// fields to be processed before the validation occurs.
// NOTE: ensure that all nested config validation methods are called here.
func (c Config) Validate() (err error) {
	if c.Mode != gin.ReleaseMode && c.Mode != gin.DebugMode && c.Mode != gin.TestMode {
		return fmt.Errorf("invalid configuration: %q is not a valid gin mode", c.Mode)
	}

	return nil
}

func (c Config) GetLogLevel() zerolog.Level {
	return zerolog.Level(c.LogLevel)
}

func (c WebConfig) Validate() (err error) {
	// If not enabled, do not validate the config.
	if !c.Enabled {
		return nil
	}

	// If enabled but neither UI or API is enabled, return a warning
	if c.Enabled && !c.APIEnabled && !c.UIEnabled {
		return errors.New("invalid configuration: if enabled, either the api, ui, or both need to be enabled")
	}

	if c.BindAddr == "" {
		return errors.New("invalid configuration: bindaddr is required")
	}

	if c.Origin == "" {
		return errors.New("invalid configuration: origin is required")
	}

	return nil
}

func (c InferenceConfig) Validate() (err error) {
	if c.EndpointURL == "" {
		return errors.New("invalid configuration: endpoint url is required")
	}

	return nil
}

func (c RadishConfig) Validate() (err error) {
	if c.Workers < 1 {
		return errors.New("invalid configuration: number of workers must be greater than 0")
	}

	if c.QueueSize < 0 {
		return errors.New("invalid configuration: queue size must be greater than or equal to 0")
	}

	return nil
}

func (c RadishConfig) Options() (opts []radish.Option) {
	opts = append(opts, radish.WithWorkers(c.Workers))
	opts = append(opts, radish.WithQueueSize(c.QueueSize))
	return opts
}

func (c TaskConfig) Validate() (err error) {
	if c.AppName == "" {
		return errors.New("invalid configuration: app name is required")
	}

	if c.BrokerURL == "" {
		return errors.New("invalid configuration: broker url is required")
	}

	if c.BackendURL == "" {
		return errors.New("invalid configuration: backend url is required")
	}

	if c.NumWorkers < 1 {
		return errors.New("invalid configuration: number of workers must be greater than 0")
	}

	if c.TaskInterval <= 0 {
		return errors.New("invalid configuration: task interval must be greater than 0")
	}

	return nil
}

// Constructs the full task name for the given task configuration.
func (c TaskConfig) TaskName(task string) string {
	return fmt.Sprintf("%s.tasks.%s", c.AppName, task)
}
