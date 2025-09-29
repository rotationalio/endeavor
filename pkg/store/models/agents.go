package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
)

// Agents manage tasks directly and are the output of Endeavor. Agents are
// not meant to be autonomous, but are instead more like coordinators or managers that
// perform high level tasks in an application context.
type Agent struct {
	BaseModel
	Name        string  // Name of the agent
	Description string  // Brief description of the agent
	Slug        string  // Slug for reference in URLs
	tasks       []*Task // Tasks managed by this agent
}

type AgentPage struct {
	Page
	Agents []*Agent
}

//===========================================================================
// Scanning and Params
//===========================================================================

func (k *Agent) Scan(scanner Scanner) error {
	return scanner.Scan(
		&k.ID,
		&k.Name,
		&k.Description,
		&k.Slug,
		&k.Created,
		&k.Modified,
	)
}

func (k *Agent) Params() []any {
	return []any{
		sql.Named("id", k.ID),
		sql.Named("name", k.Name),
		sql.Named("description", k.Description),
		sql.Named("slug", k.Slug),
		sql.Named("created", k.Created),
		sql.Named("modified", k.Modified),
	}
}

//===========================================================================
// Associations
//===========================================================================

func (k *Agent) Tasks() ([]*Task, error) {
	if k.tasks == nil {
		return nil, errors.ErrMissingAssociation
	}
	return k.tasks, nil
}

func (k *Agent) SetTasks(tasks []*Task) {
	k.tasks = tasks
}
