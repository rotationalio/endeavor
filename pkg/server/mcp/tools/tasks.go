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

// ListTasksInput retrieves one task or lists the tasks of an agent.
type ListTasksInput struct {
	Agent      string `json:"agent" jsonschema:"Agent ULID or slug that owns the tasks."`
	Identifier string `json:"identifier,omitempty" jsonschema:"Retrieve one task by ULID or slug."`
	Name       string `json:"name,omitempty" jsonschema:"Filter by exact task name."`
	State      string `json:"state,omitempty" jsonschema:"Filter by task state: draft, experimenting, or deployed."`
	PageSize   int    `json:"page_size,omitempty" jsonschema:"Maximum number of tasks to return."`
	Offset     int    `json:"offset,omitempty" jsonschema:"Number of tasks to skip."`
	Compact    bool   `json:"compact,omitempty" jsonschema:"Return only the basic task fields."`
}

// Validate checks that the input is internally consistent.
func (in ListTasksInput) Validate() error {
	if in.Agent == "" {
		return NewToolError("agent is required", nil)
	}

	if in.Identifier != "" {
		if in.Name != "" || in.State != "" || in.PageSize != 0 || in.Offset != 0 {
			return NewToolError("identifier cannot be combined with name, state, or pagination", nil)
		}
		return nil
	}

	if in.State != "" {
		state, err := enum.ParseTaskState(in.State)
		if err != nil || state == enum.TaskStateUnknown {
			return NewToolError("state must be one of: draft, experimenting, deployed", err)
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

// ListTasksTool registers combined task list and retrieve behavior.
func ListTasksTool(st *store.Store) Tool {
	return typedTool(ListTasksToolName, "List an agent's tasks, filtered by name or state, or retrieve one by identifier.",
		Behavior{ReadOnly: true, Idempotent: true},
		func(ctx context.Context, in ListTasksInput) (any, error) {
			if err := in.Validate(); err != nil {
				return nil, err
			}

			// Retrieve a single task if an identifier is specified.
			if in.Identifier != "" {
				task, err := operations.RetrieveTask(ctx, st, in.Agent, in.Identifier)
				if err != nil {
					return nil, safeOperationError("unable to retrieve task", err)
				}
				if in.Compact {
					return TaskResults[TaskSummary]{Tasks: []TaskSummary{taskSummary(task)}}, nil
				}
				return TaskResults[*api.Task]{Tasks: []*api.Task{task}}, nil
			}

			// Otherwise list with paging and filters.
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
