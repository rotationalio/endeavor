package tools

import (
	"context"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/server/operations"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// CreateTaskInput identifies the owning agent and supplies the new task's fields.
type CreateTaskInput struct {
	Agent string         `json:"agent" jsonschema:"Agent ULID or slug that will own the task."`
	Task  api.TaskCreate `json:"task" jsonschema:"Writable fields of the new task."`
}

// UpdateTaskInput identifies a task under an agent and supplies its field replacements.
type UpdateTaskInput struct {
	Agent      string         `json:"agent" jsonschema:"Agent ULID or slug that owns the task."`
	Identifier string         `json:"identifier" jsonschema:"Task ULID or slug."`
	Task       api.TaskUpdate `json:"task" jsonschema:"Writable fields to replace."`
}

// GetTaskInput identifies one task under an agent.
type GetTaskInput struct {
	Agent      string `json:"agent" jsonschema:"Agent ULID or slug that owns the task."`
	Identifier string `json:"identifier" jsonschema:"Task ULID or slug."`
}

// ListTasksInput lists the tasks of an agent.
type ListTasksInput struct {
	Agent    string `json:"agent" jsonschema:"Agent ULID or slug that owns the tasks."`
	Name     string `json:"name,omitempty" jsonschema:"Filter by exact task name."`
	State    string `json:"state,omitempty" jsonschema:"Filter by task state: draft, experimenting, or deployed."`
	PageSize int    `json:"page_size,omitempty" jsonschema:"Maximum number of tasks to return."`
	Offset   int    `json:"offset,omitempty" jsonschema:"Number of tasks to skip."`
	Compact  bool   `json:"compact,omitempty" jsonschema:"Return only the basic task fields."`
}

// Validate checks that the input is internally consistent.
func (in ListTasksInput) Validate() error {
	if in.Agent == "" {
		return NewToolError("agent is required", nil).WithOutcome(OutcomeInvalidArgs)
	}

	if in.State != "" {
		state, err := enum.ParseTaskState(in.State)
		if err != nil || state == enum.TaskStateUnknown {
			return NewToolError("state must be one of: draft, experimenting, deployed", err).
				WithOutcome(OutcomeInvalidArgs).
				WithCategory(CategoryInvalidValue)
		}
	}
	return nil
}

// PageQuery returns the pagination parameters of the input.
func (in ListTasksInput) PageQuery() paging.PageQuery {
	return paging.PageQuery{PageSize: in.PageSize, Offset: in.Offset}
}

// Filter converts the input into a list filter with paging, ordering, and the
// name and state filters applied. Call Validate first; an invalid state is ignored.
func (in ListTasksInput) Filter(defaultOrder ...string) *filter.Filter {
	query := in.PageQuery()
	f := query.Filter(defaultOrder...)

	if in.Name != "" {
		f = f.And("name", filter.Eq, in.Name)
	}
	if in.State != "" {
		if state, err := enum.ParseTaskState(in.State); err == nil && state != enum.TaskStateUnknown {
			f = f.And("status", filter.Eq, state)
		}
	}
	return f
}

// TaskSummary is the compact task projection returned by list_tasks.
type TaskSummary struct {
	ID          ulid.ULID      `json:"id"`
	Name        string         `json:"name"`
	Slug        string         `json:"slug"`
	Description string         `json:"description"`
	Status      enum.TaskState `json:"status"`
}

// TaskResults keeps full and compact list results in the same envelope.
type TaskResults[T any] struct {
	Page  *paging.Page `json:"page"`
	Tasks []T          `json:"tasks"`
}

// CreateTaskTool registers the API-backed task create operation.
func CreateTaskTool(st *store.Store) Tool {
	return typedTool(CreateTaskToolName, "Create a task under an agent.",
		Behavior{ReadOnly: false, Destructive: false, Idempotent: false},
		func(ctx context.Context, in CreateTaskInput) (*api.Task, error) {
			out, err := operations.CreateTask(ctx, st, in.Agent, in.Task)
			return out, safeOperationError("invalid create_task arguments", err)
		},
		nil,
	)
}

// UpdateTaskTool registers the PATCH-style task update operation.
func UpdateTaskTool(st *store.Store) Tool {
	return typedTool(UpdateTaskToolName, "Replace supplied task fields; omitted fields are unchanged.",
		Behavior{ReadOnly: false, Destructive: true, Idempotent: false},
		func(ctx context.Context, in UpdateTaskInput) (*api.Task, error) {
			out, err := operations.PatchTask(ctx, st, in.Agent, in.Identifier, in.Task)
			return out, safeOperationError("invalid update_task arguments", err)
		},
		nil,
	)
}

// GetTaskTool registers single-task retrieval under an agent.
func GetTaskTool(st *store.Store) Tool {
	return typedTool(GetTaskToolName, "Get one task of an agent by ULID or slug.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in GetTaskInput) (*api.Task, error) {
			if in.Agent == "" {
				return nil, NewToolError("agent is required", nil).WithOutcome(OutcomeInvalidArgs)
			}
			if in.Identifier == "" {
				return nil, NewToolError("identifier is required", nil).WithOutcome(OutcomeInvalidArgs)
			}
			out, err := operations.RetrieveTask(ctx, st, in.Agent, in.Identifier)
			return out, safeOperationError("unable to retrieve task", err)
		},
		nil,
	)
}

// ListTasksTool registers task listing with filtering and pagination.
func ListTasksTool(st *store.Store) Tool {
	return typedTool(ListTasksToolName, "List an agent's tasks, filtered by name or state.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in ListTasksInput) (any, error) {
			if err := in.Validate(); err != nil {
				return nil, err
			}

			// List with paging and filters.
			tasks, err := operations.ListTasks(ctx, st, in.Agent, in.Filter("-created"))
			if err != nil {
				return nil, safeOperationError("unable to list tasks", err)
			}
			query := in.PageQuery()
			page := paging.NewPage(&query)
			if in.Compact {
				out := make([]TaskSummary, 0, len(tasks))
				for _, task := range tasks {
					out = append(out, taskSummary(task))
				}
				return TaskResults[TaskSummary]{Page: page, Tasks: out}, nil
			}
			return &api.TaskList{Page: page, Tasks: tasks}, nil
		},
		nil,
	)
}

// taskSummary constructs a compact projection from a task.
func taskSummary(task *api.Task) TaskSummary {
	return TaskSummary{ID: task.ID, Name: task.Name, Slug: task.Slug, Description: task.Description, Status: task.Status}
}
