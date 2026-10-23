package beacon

import (
	"os"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/horizon/archive"
	"go.rtnl.ai/horizon/task"
)

// TaskArchive contains validated tasks keyed by their normalized routes.
type TaskArchive struct {
	Tasks map[string]*task.Task
}

// zipOK reports whether path points to a non-empty file that validates as a
// Horizon task archive.
func zipOK(path string) (bool, error) {
	_, ok, err := loadTaskArchive(path)
	return ok, err
}

// loadTaskArchive loads a valid archive and reports whether the path exists.
func loadTaskArchive(path string) (*TaskArchive, bool, error) {
	st, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	if st.IsDir() || st.Size() == 0 {
		return nil, false, nil
	}

	archive, err := LoadTaskArchive(path)
	if err != nil {
		return nil, false, &ArchiveError{Op: "validate", Err: err}
	}
	return archive, true, nil
}

// LoadTaskArchive reads and validates every task in a Horizon archive.
func LoadTaskArchive(path string) (loaded *TaskArchive, err error) {
	loader, err := archive.Open(path, archive.ModeRead)
	if err != nil {
		return nil, &ArchiveError{Op: "open", Err: err}
	}
	defer func() {
		if closeErr := loader.Close(); closeErr != nil {
			err = errors.Join(err, &ArchiveError{Op: "close", Err: closeErr})
		}
	}()

	tasks := make(map[string]*task.Task)
	for tsk := range loader.Tasks() {
		if err = validateArchiveTask(tsk); err != nil {
			return nil, &ArchiveError{Op: "task", Err: err}
		}

		// Compass clients address archive tasks under /api/compass/.
		route := "compass/" + strings.TrimPrefix(normalizeArchiveRoute(tsk.Slug), "compass/")
		if _, exists := tasks[route]; exists {
			return nil, &ArchiveError{Op: "route", Err: errors.Fmt("duplicate task route %q", route)}
		}
		if err = execution.Stamp(tsk, execution.UsageOnly); err != nil {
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
	return &TaskArchive{Tasks: tasks}, nil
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
