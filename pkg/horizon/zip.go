package horizon

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"iter"
	"os"
	"path/filepath"

	"go.rtnl.ai/ulid"
	yaml "gopkg.in/yaml.v2"
)

//============================================================================
// Zip File Import/Export Format for Agents and Tasks
//============================================================================

type Mode uint8

const (
	ModeRead   Mode = 'r'
	ModeWrite  Mode = 'w'
	ModeAppend Mode = 'a'
)

// File allows for the import and export of agents and tasks from a zip file and
// implements both the Importer and Exporter interfaces. The mode the File is opened
// determines whether or not it is an importer or an exporter.
type File struct {
	mode     Mode
	path     string
	reader   *zip.ReadCloser
	writer   *zip.Writer
	manifest *Manifest
	err      error
	file     *os.File
}

var _ Importer = (*File)(nil)
var _ Exporter = (*File)(nil)

// Manifest is a record of the agents and tasks available in the zip file.
type Manifest struct {
	Agents []Entry `json:"agents" yaml:"agents" msg:"agents"` // the agents available in the manifest
	Tasks  []Entry `json:"tasks" yaml:"tasks" msg:"tasks"`    // the tasks available in the manifest
}

// Entry is a record of the path to the agent or task in the zip file.
type Entry struct {
	ID   ulid.ULID `json:"id,omitempty" yaml:"id,omitempty" msg:"id,omitempty"`       // the ID of the entry
	Slug string    `json:"slug,omitempty" yaml:"slug,omitempty" msg:"slug,omitempty"` // the slug of the entry
	Path string    `json:"path" yaml:"path" msg:"path"`                               // the path of the entry
}

func Open(path string, mode Mode) (f *File, err error) {
	f = &File{
		mode: mode,
		path: path,
		err:  nil,
	}

	switch mode {
	case ModeRead:
		// Open the zip file for reading.
		if f.reader, err = zip.OpenReader(path); err != nil {
			return nil, err
		}
	case ModeWrite:
		// Create a new zip file for writing (any old file will be overwritten).
		if f.file, err = os.Create(path); err != nil {
			return nil, err
		}
		f.writer = zip.NewWriter(f.file)
	case ModeAppend:
		// Copy the existing zip file to a temporary file. Open the existing zip file
		// for writing (truncating it) then copy the contents to the new file, which is
		// now ready to have new agents and tasks added to it.
		// If the above process fails at any point, make a good faith effort to restore
		// the original file.
		var (
			tmp     string
			restore func() error
		)

		if tmp, restore, err = tempArchive(path); err != nil {
			return nil, err
		}
		defer os.Remove(tmp)

		if f.file, err = os.Create(path); err != nil {
			return nil, errors.Join(err, restore())
		}

	default:
		return nil, fmt.Errorf("unsupported mode: %q", mode)
	}
	return f, nil
}

// Close the file and clean up any resources.
func (f *File) Close() (err error) {
	if f.reader != nil {
		err = errors.Join(err, fmt.Errorf("failed to close reader: %w", f.reader.Close()))
		f.reader = nil
	}
	if f.writer != nil {
		err = errors.Join(err, fmt.Errorf("failed to close writer: %w", f.writer.Close()))
		f.writer = nil
	}
	if f.file != nil {
		err = errors.Join(err, fmt.Errorf("failed to close archive file: %w", f.file.Close()))
		f.file = nil
	}
	return err
}

// Import agents from the zip file as long as the file is open for reading.
// NOTE: this method is not safe for concurrent use.
func (f *File) Agents() iter.Seq[*Agent] {
	return func(yield func(*Agent) bool) {

	}
}

// Import tasks from the zip file as long as the file is open for reading.
// NOTE: this method is not safe for concurrent use.
func (f *File) Tasks() iter.Seq[*Task] {
	return func(yield func(*Task) bool) {

	}
}

// Return the error that occurred during the import.
// NOTE: this method is not safe for concurrent use.
func (f *File) Err() error {
	return f.err
}

// Export agents to the zip file as long as the file is open for writing.
// NOTE: this method is not safe for concurrent use.
func (f *File) Agent(...*Agent) error {
	return f.err
}

// Export tasks to the zip file as long as the file is open for writing.
// NOTE: this method is not safe for concurrent use.
func (f *File) Task(...*Task) error {
	return f.err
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

func tempArchive(in string) (out string, restore func() error, err error) {
	var tmp *os.File
	if tmp, err = os.CreateTemp("", "horizon-*.zip"); err != nil {
		return "", nil, fmt.Errorf("failed to create temporary file for horizon archive: %w", err)
	}
	defer tmp.Close()

	var f fs.File
	if f, err = os.Open(in); err != nil {
		return "", nil, fmt.Errorf("failed to open source file for horizon archive: %w", err)
	}
	defer f.Close()

	if _, err = io.Copy(tmp, f); err != nil {
		return "", nil, fmt.Errorf("failed to copy source file to temporary file: %w", err)
	}

	// The restore function is used to restore the original file if the operation fails.
	out = tmp.Name()
	restore = func() error {
		defer os.Remove(out)
		var dst *os.File
		if dst, err = os.Create(in); err != nil {
			return fmt.Errorf("could not restore original archive after error: %w", err)
		}
		defer dst.Close()

		var src *os.File
		if src, err = os.Open(out); err != nil {
			return fmt.Errorf("could not restore original archive after error: %w", err)
		}
		defer src.Close()

		if _, err = io.Copy(dst, src); err != nil {
			return fmt.Errorf("failed to copy restored archive to original file: %w", err)
		}

		return nil
	}

	return out, restore, nil
}
