// Package experiment provides Horizon transfer adapters for Endeavor Experiments.
package experiment

import (
	"context"
	"iter"
	"slices"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/ulid"
)

// Projects selected Experiments into Horizon Agents and Tasks.
type Exporter struct {
	IDs    []ulid.ULID
	agents *horizon.Agents
	tasks  *horizon.Tasks
}

var _ horizon.Exporter = (*Exporter)(nil)

// Loads and projects the supplied Experiment IDs from the store into a fully
// prepared [Exporter].
func Export(ctx context.Context, st *store.Store, ids []ulid.ULID) (*Exporter, error) {
	normalized, err := normalizeIDs(ids)
	if err != nil {
		return nil, err
	}
	if st == nil {
		return nil, ErrStoreRequired
	}

	exporter := &Exporter{IDs: normalized}
	if err := st.WithReadOnly(ctx, exporter.load); err != nil {
		return nil, err
	}

	return exporter, nil
}

// Returns the prepared Horizon Agents.
func (e *Exporter) Agents() iter.Seq[*horizon.Agent] {
	return func(yield func(*horizon.Agent) bool) {
		if e.agents == nil {
			return
		}
		for i := range *e.agents {
			if !yield(&(*e.agents)[i]) {
				return
			}
		}
	}
}

// Returns the prepared runtime-ready Horizon Tasks.
func (e *Exporter) Tasks() iter.Seq[*horizon.Task] {
	return func(yield func(*horizon.Task) bool) {
		if e.tasks == nil {
			return
		}
		for i := range *e.tasks {
			if !yield(&(*e.tasks)[i]) {
				return
			}
		}
	}
}

// Satisfies [horizon.Exporter] because all export work is completed by [Export].
func (e *Exporter) Close() error {
	return nil
}

// Satisfies [horizon.Exporter] because all export work is completed by [Export].
func (e *Exporter) Err() error {
	return nil
}

// Retrieves the selected Experiments and prepares their Horizon documents.
func (e *Exporter) load(tx *store.Txn) (err error) {
	agents := make(horizon.Agents, 0, len(e.IDs))
	tasks := make(horizon.Tasks, 0, len(e.IDs))
	seenTasks := make(map[string]struct{}, len(e.IDs))

	for _, id := range e.IDs {
		experiment, err := tx.RetrieveExperiment(id)
		if err != nil {
			return err
		}
		if experiment == nil {
			return ErrExperimentNil
		}
		if !isExportable(experiment.Status) {
			return &NotExportableError{
				ID:     experiment.ID,
				Status: experiment.Status,
			}
		}

		if err := experiment.AttachHorizon(tx); err != nil {
			return err
		}

		projector, err := NewProjector(experiment)
		if err != nil {
			return err
		}

		task, err := projector.Task()
		if err != nil {
			return err
		}

		taskKey := objectKey(experiment.Task.ID, task.Slug)
		if _, ok := seenTasks[taskKey]; !ok {
			seenTasks[taskKey] = struct{}{}
			tasks = append(tasks, *task)
		}

		agent, err := projector.Agent()
		if err != nil {
			return err
		}
		agents = append(agents, *agent)
	}

	agents.Normalize()
	e.agents = &agents
	e.tasks = &tasks
	return nil
}

// Removes duplicate Experiment IDs and orders them for stable database access
// and archive output.
func normalizeIDs(ids []ulid.ULID) ([]ulid.ULID, error) {
	if len(ids) == 0 {
		return nil, ErrExperimentIDsRequired
	}

	unique := make(map[ulid.ULID]struct{}, len(ids))
	normalized := make([]ulid.ULID, 0, len(ids))
	for _, id := range ids {
		if id.IsZero() {
			return nil, ErrExperimentIDZero
		}
		if _, ok := unique[id]; ok {
			continue
		}
		unique[id] = struct{}{}
		normalized = append(normalized, id)
	}

	slices.SortStableFunc(normalized, func(left, right ulid.ULID) int {
		return left.Compare(right)
	})
	return normalized, nil
}

// Returns whether an Experiment is in a final state and can be exported to Horizon.
func isExportable(status enum.ExperimentStatus) bool {
	return status == enum.ExperimentStatusReview || status == enum.ExperimentStatusCompleted
}

// Returns a stable identity for a Horizon object.
func objectKey(id ulid.ULID, slug string) string {
	if !id.IsZero() {
		return "id:" + id.String()
	}
	return "slug:" + slug
}
