package models

import (
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/slugify"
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

var _ Model = (*Agent)(nil)

//===========================================================================
// Database Methods
//===========================================================================

// Prepare updates the ID and timestamps of the base model and also updates the slug.
func (k *Agent) Prepare() (created bool, err error) {
	if k.Slug == "" && k.Name != "" {
		k.Slug = slugify.Slugify(k.Name)
	}
	return k.BaseModel.Prepare()
}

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
		k.ID,
		k.Name,
		k.Description,
		k.Slug,
		k.Created,
		k.Modified,
	}
}

func (k *Agent) UpdateParams() []any {
	return []any{
		k.Name,
		k.Description,
		k.Slug,
		k.Modified,
		k.ID,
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
