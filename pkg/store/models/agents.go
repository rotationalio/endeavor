package models

import (
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"go.rtnl.ai/ulid"
)

// Agents perform predefined workflows and are the output of Endeavor. Agents are
// not meant to be autonomous, but are instead more like coordinators or managers that
// perform high level tasks in an application context.
type Agent struct {
	BaseModel
	WorkflowIDs []ulid.ULID `json:"workflow_ids"` // IDs of the workflows that the agent can perform
	Name        string      `json:"name"`         // Name of the agent
	Description string      `json:"description"`  // Brief description of the agent
}

// Workflow refers to a specific business process or tasks that could be performed by
// humans but are instead performed by agents. Workflows contain a collection of Tasks
// that have to be completed to achieve the desired outcome.
type Workflow struct {
	BaseModel
	AgentID     ulid.ULID   `json:"agent_id"`    // The ID of the agent that can perform this workflow
	TaskIDs     []ulid.ULID `json:"task_ids"`    // IDs of the tasks in the workflow
	Name        string      `json:"name"`        // Name of the workflow
	Description string      `json:"description"` // Brief description of the workflow
	Steps       *DAG        `json:"steps"`       // Steps in the workflow
	tasks       []Task
}

func (w *Workflow) SetTasks(tasks []Task) {
	w.tasks = tasks
	if len(tasks) > 0 {
		w.TaskIDs = make([]ulid.ULID, len(tasks))
		for i, task := range tasks {
			w.TaskIDs[i] = task.ID
		}
	}
}

func (w *Workflow) Tasks() ([]Task, error) {
	if w.tasks == nil {
		return nil, errors.ErrMissingAssociation
	}
	return w.tasks, nil
}
