package config

// TasksConfig specifies the configuration for production tasks and loading tasks from a directory
// The loader path should be a directory that contains agent/task.json files for each task
// NOTE: this config is semi-temporary: import/export functionality will change this configuration
// TODO: add config tests for this once finalized
// TODO: refactor to task import globs to find horizon archive files.
type TasksConfig struct {
	EnableLoader bool   `split_words:"true" default:"false" desc:"if true, tasks will be loaded from the specified path"`
	LoaderPath   string `split_words:"true" default:"tasks" desc:"the path to the tasks loader package; this should point to a ZIP file that contains the Horizon tasks archive."`
	Beacon       BeaconConfig
}
