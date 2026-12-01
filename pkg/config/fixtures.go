package config

// FixturesConfig configures static fixtures for the server.
type FixturesConfig struct {
	Enabled       bool   `split_words:"true" default:"false" desc:"if true, static fixtures will be served from the filesystem"`
	UsageMetrics  string `split_words:"true" default:"" desc:"the path to the usage metrics fixture"`
	UsageActivity string `split_words:"true" default:"" desc:"the path to the usage activity fixture"`
}
