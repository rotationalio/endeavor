package horizon

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io/fs"
	"path/filepath"

	"go.rtnl.ai/ulid"
	yaml "gopkg.in/yaml.v2"
)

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
	var (
		archive  *zip.ReadCloser
		mf       *zip.File
		manifest Manifest
	)

	if archive, err = zip.OpenReader(path); err != nil {
		return nil, nil, err
	}
	defer archive.Close()

	// Load the manifest from the zip file.
	if mf, err = findManifest(archive); err != nil {
		return nil, nil, err
	}

	// Read the manifest from the zip file.
	if err = readFile(archive, mf.Name, &manifest); err != nil {
		return nil, nil, err
	}

	// Load the agents from the zip file.
	agents = make(Agents, len(manifest.Agents))
	for i, agent := range manifest.Agents {
		if err = readFile(archive, agent.Path, &agents[i]); err != nil {
			return nil, nil, fmt.Errorf("failed to read agent %d from %s: %w", i, agent.Path, err)
		}
	}

	// Load the tasks from the zip file.
	tasks = make(Tasks, len(manifest.Tasks))
	for i, task := range manifest.Tasks {
		if err = readFile(archive, task.Path, &tasks[i]); err != nil {
			return nil, nil, fmt.Errorf("failed to read task %d from %s: %w", i, task.Path, err)
		}
	}

	return agents, tasks, nil
}

func findManifest(archive *zip.ReadCloser) (f *zip.File, err error) {
	for _, f = range archive.File {
		if f.Name == "manifest.yaml" || f.Name == "manifest.json" {
			return f, nil
		}
	}
	return nil, ErrManifestNotFound
}

func readFile(archive *zip.ReadCloser, path string, v any) (err error) {
	var f fs.File
	if f, err = archive.Open(path); err != nil {
		return err
	}
	defer f.Close()

	switch filepath.Ext(path) {
	case ".yaml", ".yml":
		if err = yaml.NewDecoder(f).Decode(v); err != nil {
			return err
		}
	case ".json":
		if err = json.NewDecoder(f).Decode(v); err != nil {
			return err
		}
	default:
		err = fmt.Errorf("unsupported file type: %s", filepath.Ext(path))
	}
	return nil
}
