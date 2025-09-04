package models

import (
	"go.rtnl.ai/endeavor/pkg/slug"
	"go.rtnl.ai/ulid"
)

// Agents manage tasks directly and are the output of Endeavor. Agents are
// not meant to be autonomous, but are instead more like coordinators or managers that
// perform high level tasks in an application context.
type Agent struct {
	BaseModel
	TaskIDs     []ulid.ULID `json:"task_ids"`    // List of task IDs associated with this agent
	Name        string      `json:"name"`        // Name of the agent
	Description string      `json:"description"` // Brief description of the agent
	Slug        string      `json:"slug"`        // Slug for reference in URLs
}

// Create a readable slug from the name and ID. The slug is not guaranteed to be unique
// because we only use part of the ID.
func (a *Agent) MakeSlug() {
	a.Slug = slug.Make(a.Name + "-" + a.ID.String()[22:26])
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
