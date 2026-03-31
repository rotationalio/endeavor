package horizon

import "go.rtnl.ai/ulid"

type Manifest struct {
	Agents []Entry `json:"agents" yaml:"agents" msg:"agents"` // the agents available in the manifest
	Tasks  []Entry `json:"tasks" yaml:"tasks" msg:"tasks"`    // the tasks available in the manifest
}

type Entry struct {
	ID   ulid.ULID `json:"id,omitempty" yaml:"id,omitempty" msg:"id,omitempty"`       // the ID of the entry
	Slug string    `json:"slug,omitempty" yaml:"slug,omitempty" msg:"slug,omitempty"` // the slug of the entry
	Path string    `json:"path" yaml:"path" msg:"path"`                               // the path of the entry
}

// Loads agent and task configurations from a zip file on disk. The loader depends
// entirely on the presence of a top-level manifest.yaml or manifest.json file. The only
// objects read are the ones described in the manifest. All other files in the zip are
// ignored so that other resources can be included in the zip file without error.
func Load(path string) (agents Agents, tasks Tasks, err error) {
	return agents, tasks, nil
}
