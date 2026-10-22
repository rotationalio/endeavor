package config

// TasksConfig configures the Compass task archive and optional Beacon refresh.
// LoaderPath points to a Horizon ZIP archive, not a directory of task definitions.
type TasksConfig struct {
	EnableLoader bool   `split_words:"true" default:"false" desc:"if true, tasks will be loaded from the specified path"`
	LoaderPath   string `split_words:"true" default:"tasks" desc:"the path to the tasks loader package; this should point to a ZIP file that contains the Horizon tasks archive."`
	Beacon       BeaconConfig
}
