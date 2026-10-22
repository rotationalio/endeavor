package beacon

import (
	"os"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/archive"
	"go.rtnl.ai/horizon/task"
)

// zipOK reports whether path points to a non-empty file that validates as a
// Horizon task archive.
func zipOK(path string) (ok bool, err error) {
	// Check if the file exists and obtain its info.
	var st os.FileInfo
	if st, err = os.Stat(path); err != nil {
		// If the file does not exist, consider it not OK (but not an error).
		if os.IsNotExist(err) {
			return false, nil
		}
		// For all other stat errors, return error.
		return false, err
	}

	// Must be a regular file and not empty.
	if st.IsDir() || st.Size() == 0 {
		return false, nil
	}

	// Load the task archive and validate each task.
	if _, err = LoadTaskArchive(path); err != nil {
		return false, &ArchiveError{Op: "validate", Err: err}
	}
	return true, nil
}

// LoadTaskArchive reads and validates every task in a Horizon archive.
func LoadTaskArchive(path string) (tasks map[string]*task.Task, err error) {
	loader, err := archive.Open(path, archive.ModeRead)
	if err != nil {
		return nil, &ArchiveError{Op: "open", Err: err}
	}
	defer func() {
		if closeErr := loader.Close(); closeErr != nil {
			err = errors.Join(err, &ArchiveError{Op: "close", Err: closeErr})
		}
	}()

	tasks = make(map[string]*task.Task)
	for tsk := range loader.Tasks() {
		if err = validateArchiveTask(tsk); err != nil {
			return nil, &ArchiveError{Op: "task", Err: err}
		}

		route := normalizeArchiveRoute(tsk.Slug)
		if _, exists := tasks[route]; exists {
			return nil, &ArchiveError{Op: "route", Err: errors.Fmt("duplicate task route %q", route)}
		}
		if err = models.StampExecutionKind(tsk, models.ExecutionKindUsageOnly); err != nil {
			return nil, &ArchiveError{Op: "task policy", Err: err}
		}
		tasks[route] = tsk
	}
	if err = loader.Err(); err != nil {
		return nil, &ArchiveError{Op: "read", Err: err}
	}
	if len(tasks) == 0 {
		return nil, &ArchiveError{Op: "read", Err: errors.New("archive contains no tasks")}
	}
	return tasks, nil
}

// validateArchiveTask checks fields required to register a task route.
func validateArchiveTask(tsk *task.Task) error {
	if tsk == nil {
		return errors.New("archive contains an empty task")
	}
	if normalizeArchiveRoute(tsk.Slug) == "" {
		return errors.New("task slug is required")
	}
	if strings.TrimSpace(tsk.Model.Slug) == "" {
		return errors.New("task model slug is required")
	}
	if tsk.Output == nil {
		return errors.New("task output configuration is required")
	}
	if len(tsk.Prompts) == 0 {
		return errors.New("task prompts are required")
	}
	return nil
}

// normalizeArchiveRoute removes the surrounding whitespace and slashes from a task slug.
func normalizeArchiveRoute(route string) string {
	return strings.Trim(strings.TrimSpace(route), "/")
}
