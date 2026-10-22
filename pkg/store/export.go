package store

import (
	"context"
	"iter"
	"slices"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/ulid"
)

// ExperimentExporter handles exporting experiments from the store to horizon.
type ExperimentExporter struct {
	tasks map[ulid.ULID]*task.Task
}

var _ task.Exporter = (*ExperimentExporter)(nil)

// Add experiments to the exporter by performing lookup by ID.
func (e *ExperimentExporter) AddExperimentIDs(ctx context.Context, st *Store, ids []ulid.ULID) (err error) {
	if e.tasks == nil {
		e.tasks = make(map[ulid.ULID]*task.Task)
	}

	return st.WithReadOnly(ctx, func(tx *Txn) (err error) {
		for _, id := range ids {
			if _, ok := e.tasks[id]; ok {
				continue
			}

			var t *task.Task
			if t, err = e.load(tx, id); err != nil {
				return err
			}
			e.tasks[id] = t
		}
		return nil
	})
}

func (e *ExperimentExporter) load(tx *Txn, id ulid.ULID) (t *task.Task, err error) {
	// Load the experiment from the database.
	var experiment *models.Experiment
	if experiment, err = tx.RetrieveExperiment(id); err != nil {
		return nil, err
	}

	// Ensure this experiment can be exported.
	if !experiment.IsExportable() {
		return nil, &errors.NotExportableError{ID: id, Status: experiment.Status}
	}

	// Convert the experiment to a horizon task.
	if err = experiment.AttachHorizon(tx); err != nil {
		return nil, err
	}

	return experiment.Horizon()
}

func (e *ExperimentExporter) Tasks() iter.Seq[*task.Task] {
	return func(yield func(*task.Task) bool) {
		if e.tasks == nil {
			return
		}

		tasks := make([]*task.Task, 0, len(e.tasks))
		for _, task := range e.tasks {
			tasks = append(tasks, task)
		}
		slices.SortFunc(tasks, func(a, b *task.Task) int {
			return a.ID.Compare(b.ID)
		})
		for _, task := range tasks {
			if !yield(task) {
				return
			}
		}
	}
}

func (e *ExperimentExporter) Close() error {
	return nil
}

func (e *ExperimentExporter) Err() error {
	return nil
}

// ReleaseExporter handles exporting releases from the store to horizon.
type ReleaseExporter struct {
	tasks map[ulid.ULID]*task.Task
}

var _ task.Exporter = (*ReleaseExporter)(nil)

// Add releases to the exporter by performing lookup by ID.
func (e *ReleaseExporter) AddReleaseIDs(ctx context.Context, st *Store, ids []ulid.ULID) (err error) {
	if e.tasks == nil {
		e.tasks = make(map[ulid.ULID]*task.Task)
	}

	return st.WithReadOnly(ctx, func(tx *Txn) (err error) {
		for _, id := range ids {
			if _, ok := e.tasks[id]; ok {
				continue
			}

			var t *task.Task
			if t, err = e.load(tx, id); err != nil {
				return err
			}
			e.tasks[id] = t
		}
		return nil
	})
}

func (e *ReleaseExporter) load(tx *Txn, id ulid.ULID) (t *task.Task, err error) {
	// Load the release from the database.
	var release *models.Release
	if release, err = tx.RetrieveRelease(id); err != nil {
		return nil, err
	}

	// Convert the release snapshot to a task.
	if t, err = release.HorizonTask(); err != nil {
		return nil, err
	}

	// Override the snapshot version with the release version.
	t.Version = release.Version

	// Fill in missing display fields from the task model where possible.
	if release.Task != nil {
		if t.Slug == "" {
			t.Slug = release.Task.Slug
		}

		if t.Name == "" {
			t.Name = release.Task.Name
		}

		if t.Description == "" && release.Task.Description.Valid {
			t.Description = release.Task.Description.String
		}
	}

	return t, nil
}

// Yield tasks from the struct.
func (e *ReleaseExporter) Tasks() iter.Seq[*task.Task] {
	return func(yield func(*task.Task) bool) {
		if e.tasks == nil {
			return
		}

		tasks := make([]*task.Task, 0, len(e.tasks))
		for _, task := range e.tasks {
			tasks = append(tasks, task)
		}
		slices.SortFunc(tasks, func(a, b *task.Task) int {
			return a.ID.Compare(b.ID)
		})
		for _, task := range tasks {
			if !yield(task) {
				return
			}
		}
	}
}

func (e *ReleaseExporter) Close() error {
	return nil
}

func (e *ReleaseExporter) Err() error {
	return nil
}
