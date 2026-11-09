package operations

import (
	"context"
	"net/http"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/filter"
)

// CreateTask validates and persists a task created under the agent selected by
// ULID or slug.
func CreateTask(ctx context.Context, st *store.Store, agent string, in api.TaskCreate) (*api.Task, error) {
	agentIdentifier, err := parseULIDOrSlug(agent)
	if err != nil {
		return nil, err
	}

	out, err := in.API()
	if err != nil {
		return nil, err
	}
	out.Normalize()
	if err := out.Validate(http.MethodPost); err != nil {
		return nil, err
	}

	model, err := out.Model()
	if err != nil {
		return nil, err
	}

	err = st.WithTx(ctx, nil, func(tx *store.Txn) (err error) {
		if model.AgentID, err = tx.AgentExists(agentIdentifier); err != nil {
			return errors.Fmt("retrieve agent: %w", err)
		}
		if _, err = tx.CreateTask(model); err != nil {
			return errors.Fmt("create task: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return api.NewTask(model), nil
}

// PatchTask applies supplied fields to a task selected by ULID or slug, provided
// that it belongs to the agent selected by ULID or slug.
func PatchTask(ctx context.Context, st *store.Store, agent, task string, in api.TaskUpdate) (*api.Task, error) {
	return updateTask(ctx, st, agent, task, in, http.MethodPatch)
}

// PutTask replaces a task's writable representation using TaskUpdate input.
func PutTask(ctx context.Context, st *store.Store, agent, task string, in api.TaskUpdate) (*api.Task, error) {
	return updateTask(ctx, st, agent, task, in, http.MethodPut)
}

// updateTask applies an [api.TaskUpdate] to a task owned by the selected agent.
func updateTask(ctx context.Context, st *store.Store, agent, task string, in api.TaskUpdate, method string) (out *api.Task, err error) {
	agentIdentifier, err := parseULIDOrSlug(agent)
	if err != nil {
		return nil, err
	}
	taskIdentifier, err := parseULIDOrSlug(task)
	if err != nil {
		return nil, err
	}

	err = st.WithTx(ctx, nil, func(tx *store.Txn) error {
		agentID, err := tx.AgentExists(agentIdentifier)
		if err != nil {
			return errors.Fmt("retrieve agent: %w", err)
		}
		current, err := tx.RetrieveTask(taskIdentifier)
		if err != nil {
			return errors.Fmt("retrieve task: %w", err)
		}
		// A task outside the requested agent is reported as missing.
		if current.AgentID != agentID {
			return errors.Fmt("retrieve task: %w", errors.ErrNotFound)
		}
		currentAPI := api.NewTask(current)

		var updatedAPI *api.Task
		if method == http.MethodPut {
			updatedAPI, err = in.Put(currentAPI)
		} else {
			if in.Empty() {
				out = currentAPI
				return nil
			}
			updatedAPI, err = in.Patch(currentAPI)
		}
		if err != nil {
			return err
		}
		updatedAPI.Normalize()
		if err := updatedAPI.ValidateUpdate(); err != nil {
			return err
		}

		updated, err := updatedAPI.Model()
		if err != nil {
			return err
		}
		// Carry over server-owned fields; the store update writes status and usage.
		updated.ID = current.ID
		updated.Created = current.Created
		updated.AgentID = current.AgentID
		updated.BAOID = current.BAOID
		updated.UsageID = current.UsageID
		updated.Status = current.Status
		updated.Agent = current.Agent
		updated.Info = current.Info

		if err := tx.UpdateTask(updated); err != nil {
			return errors.Fmt("update task: %w", err)
		}
		out = api.NewTask(updated)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ListTasks returns API task DTOs for the agent selected by ULID or slug. The
// supplied filters are narrowed to that agent.
func ListTasks(ctx context.Context, st *store.Store, agent string, filters *filter.Filter) ([]*api.Task, error) {
	agentIdentifier, err := parseULIDOrSlug(agent)
	if err != nil {
		return nil, err
	}

	var tasks []*models.Task
	err = st.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		agentID, err := tx.AgentExists(agentIdentifier)
		if err != nil {
			return errors.Fmt("retrieve agent: %w", err)
		}
		if tasks, err = tx.MaterializeTasks(filters.And("agent_id", filter.Eq, agentID)); err != nil {
			return errors.Fmt("list tasks: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	out := make([]*api.Task, 0, len(tasks))
	for _, task := range tasks {
		if task != nil {
			out = append(out, api.NewTask(task))
		}
	}
	return out, nil
}

// RetrieveTask returns the task selected by ULID or slug, provided that it
// belongs to the agent selected by ULID or slug.
func RetrieveTask(ctx context.Context, st *store.Store, agent, task string) (*api.Task, error) {
	agentIdentifier, err := parseULIDOrSlug(agent)
	if err != nil {
		return nil, err
	}
	taskIdentifier, err := parseULIDOrSlug(task)
	if err != nil {
		return nil, err
	}

	var model *models.Task
	err = st.WithReadOnly(ctx, func(tx *store.Txn) (err error) {
		agentID, err := tx.AgentExists(agentIdentifier)
		if err != nil {
			return errors.Fmt("retrieve agent: %w", err)
		}
		if model, err = tx.RetrieveTask(taskIdentifier); err != nil {
			return errors.Fmt("retrieve task: %w", err)
		}
		// A task outside the requested agent is reported as missing.
		if model.AgentID != agentID {
			return errors.Fmt("retrieve task: %w", errors.ErrNotFound)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return api.NewTask(model), nil
}
