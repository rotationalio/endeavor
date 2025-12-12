package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/slugify"
)

// Agents manage tasks directly and are the output of Endeavor. Agents are
// not meant to be autonomous, but are instead more like coordinators or managers that
// perform high level tasks in an application context.
//
// NOTE: The Business Aligned Objectives (BAO) is an optional association that should be
// a 1:1 relationship. In postgres, the agent and the BAO are stored in separate tables
// and must be joined manually. In Honu, the BAO document should be directly embedded
// into the agent document, but can be queried separately if needed.
type Agent struct {
	BaseModel
	Name             string          // Name of the agent
	Description      string          // Brief description of the agent
	Slug             string          // Slug for reference in URLs
	BAOID            ulid.NullULID   // The ID of the business aligned objective (if any)
	bao              *BAO            // Business Aligned Objective (if any)
	tasks            []*Task         // Tasks managed by this agent
	numTasks         sql.NullInt64   // Number of tasks managed by this agent
	numDeployedTasks sql.NullInt64   // Number of deployed tasks managed by this agent
	numTokens        sql.NullInt64   // Total token count used by this agent
	numCosts         sql.NullFloat64 // Total cost incurred by this agent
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

// TODO: Uncomment numDeployedTasks once task deployment is implemented.
func (k *Agent) Scan(scanner Scanner) error {
	return scanner.Scan(
		&k.ID,
		&k.Name,
		&k.Description,
		&k.Slug,
		&k.BAOID,
		&k.Created,
		&k.Modified,
		&k.numTasks,
		//&k.numDeployedTasks,
		&k.numTokens,
		&k.numCosts,
	)
}

func (k *Agent) ScanSummary(scanner Scanner) error {
	return scanner.Scan(
		&k.ID,
		&k.Name,
		&k.Description,
		&k.Slug,
		&k.BAOID,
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
		k.BAOID,
		k.Created,
		k.Modified,
	}
}

func (k *Agent) UpdateParams() []any {
	return []any{
		k.Name,
		k.Description,
		k.Slug,
		k.BAOID,
		k.Modified,
		k.ID,
	}
}

//===========================================================================
// Helper Methods
//===========================================================================

func (k *Agent) CountTasks() int64 {
	return k.numTasks.Int64
}

func (k *Agent) CountDeployedTasks() int64 {
	return k.numDeployedTasks.Int64
}

func (k *Agent) CountTokens() int64 {
	return k.numTokens.Int64
}

func (k *Agent) CountCosts() int64 {
	return int64(k.numCosts.Float64)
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

func (k *Agent) BAO() (*BAO, error) {
	if k.bao == nil {
		return nil, errors.ErrMissingAssociation
	}
	return k.bao, nil
}

func (k *Agent) SetBAO(bao *BAO) error {
	// In the case where the agent is associated with a BAO, we need to ensure
	// that the provided BAO matches the one assigned to the agent.
	if k.BAOID.Valid {
		if bao == nil || bao.ID != k.BAOID.ULID {
			return errors.Join(errors.ErrConstraint, errors.New("the provided BAO does not match the one assigned to the agent"))
		}

		if !bao.AgentID.Valid || bao.AgentID.ULID != k.ID {
			return errors.Join(errors.ErrConstraint, errors.New("the provided BAO does not reference this agent"))
		}

		if bao.TaskID.Valid {
			return errors.Join(errors.ErrConstraint, errors.New("the provided BAO should not be associated with a task"))
		}

		k.bao = bao
		return nil
	}

	// Check that if the BAO is associated with an agent, it matches this agent.
	// If the BAO agent ID is null (it's being created) then ignore.
	if bao.AgentID.Valid && bao.AgentID.ULID != k.ID {
		return errors.Join(errors.ErrConstraint, errors.New("the provided BAO does not reference this agent"))
	}

	// Ensure the BAO is not associated with a task.
	if bao.TaskID.Valid {
		return errors.Join(errors.ErrConstraint, errors.New("the provided BAO should not be associated with a task"))
	}

	// If the agent does not have a BAO assigned, we can set it directly.
	if !bao.ID.IsZero() {
		k.BAOID = ulid.NullULID{ULID: bao.ID, Valid: true}
	}

	k.bao = bao
	k.bao.AgentID = ulid.NullULID{ULID: k.ID, Valid: true}
	return nil
}
