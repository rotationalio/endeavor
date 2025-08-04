package models

import "go.rtnl.ai/ulid"

// Agents perform predefined workflows and are the output of Endeavor. Agents are
// not meant to be autonomous, but are instead more like coordinators or managers that
// perform high level tasks in an application context.
type Agent struct {
	BaseModel
	TaskIDs     []ulid.ULID `json:"task_ids"`    // List of task IDs associated with this agent
	Name        string      `json:"name"`        // Name of the agent
	Description string      `json:"description"` // Brief description of the agent
}

// Workflow refers to a specific business process or tasks that could be performed by
// humans but are instead performed by agents. Workflows contain a collection of Tasks
// that have to be completed to achieve the desired outcome.
type Workflow struct {
	BaseModel
	Name        string `json:"name"`        // Name of the workflow
	Description string `json:"description"` // Brief description of the workflow
	Steps       *DAG   `json:"steps"`       // Steps in the workflow
}
