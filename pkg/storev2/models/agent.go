package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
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
	tidal.BaseModel
	Name        string        // Name of the agent
	Slug        string        // Slug for reference in URLs
	Description string        // Brief description of the agent
	BAOID       ulid.NullULID // The ID of the business aligned objective (if any)

	// Associations
	BAO  *BAO       // Business Aligned Objective (if any)
	Info *AgentInfo // Aggregated information about the agent
}

type AgentInfo struct {
	TaskCount         sql.NullInt64   // Number of tasks managed by this agent
	DeployedTaskCount sql.NullInt64   // Number of deployed tasks managed by this agent
	TokenCount        sql.NullInt64   // Total token count used by this agent to date
	TotalCost         sql.NullFloat64 // Total cost incurred by this agent to date
}

var (
	_ tidal.Model     = (*Agent)(nil)
	_ tidal.Preparer  = (*Agent)(nil)
	_ tidal.Validator = (*Agent)(nil)
)

//===========================================================================
// Model Methods
//===========================================================================

var agentFields = [7]string{
	"id",
	"name",
	"description",
	"slug",
	"bao_id",
	"created",
	"modified",
}

var agentSummaryFields = [4]string{
	"id",
	"name",
	"slug",
	"bao_id",
}

// Scan expects not only the fields from the agents table but also the per-agent
// aggregations such as the number of tasks, deployed tasks, tokens, and costs.
func (a *Agent) Scan(op tidal.Operation, scanner tidal.Scanner) error {
	switch op {
	case tidal.List:
		return a.scanSummary(scanner)
	default:
		return a.scan(scanner)
	}
}

func (a *Agent) scanSummary(scanner tidal.Scanner) error {
	return scanner.Scan(
		&a.ID,
		&a.Name,
		&a.Slug,
		&a.BAOID,
	)
}

func (a *Agent) scan(scanner tidal.Scanner) error {
	a.Info = &AgentInfo{}
	return scanner.Scan(
		&a.ID,
		&a.Name,
		&a.Description,
		&a.Slug,
		&a.BAOID,
		&a.Created,
		&a.Modified,
		&a.Info.TaskCount,
		&a.Info.DeployedTaskCount,
		&a.Info.TokenCount,
		&a.Info.TotalCost,
	)
}

// NOTE: fields omits the per-agent aggregations that should be joins in the database.
func (a *Agent) Fields(op tidal.Operation) []string {
	switch op {
	case tidal.List:
		return agentSummaryFields[:]
	default:
		return agentFields[:]
	}
}

func (a *Agent) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "id", Value: a.ID},
			{Name: "name", Value: a.Name},
			{Name: "description", Value: a.Description},
			{Name: "slug", Value: a.Slug},
			{Name: "bao_id", Value: a.BAOID},
			{Name: "modified", Value: a.Modified},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: a.ID},
			{Name: "name", Value: a.Name},
			{Name: "description", Value: a.Description},
			{Name: "slug", Value: a.Slug},
			{Name: "bao_id", Value: a.BAOID},
			{Name: "created", Value: a.Created},
			{Name: "modified", Value: a.Modified},
		}
	}
}

func (a *Agent) Prepare(op tidal.Operation) {
	a.BaseModel.Prepare(op)

	// Set the slug if it is not set and the name is provided.
	if a.Slug == "" && a.Name != "" {
		a.Slug = slugify.Slugify(a.Name)
	}

	// If the BAO is provided, ensure the IDs are set on the BAO and Agent
	// If the agent BAOID is set, or the BAO AgentID or TaskID is set do not override.
	if a.BAO != nil && (!a.BAOID.Valid && !a.BAO.AgentID.Valid && !a.BAO.TaskID.Valid) {
		// In order to allow adding an existing BAO to a new agent or to add a new BAO
		// to an existing agent, we need to prepare the BAO model as if it's being
		// created or updated based on its current state.
		if a.BAO.BaseModel.IsZero() {
			a.BAO.BaseModel.Prepare(tidal.Create)
		} else {
			a.BAO.BaseModel.Prepare(tidal.Update)
		}

		a.BAO.AgentID = ulid.NullULID{ULID: a.ID, Valid: !a.ID.IsZero()}
		a.BAOID = ulid.NullULID{ULID: a.BAO.ID, Valid: !a.BAO.ID.IsZero()}
	}
}

func (a *Agent) Validate(op tidal.Operation) (err error) {
	if a.BAO != nil {
		// If there is a BAO on this agent, it must be associated with this agent.
		if !a.BAOID.Valid || a.BAOID.ULID != a.BAO.ID {
			return errors.Join(errors.ErrConstraint, errors.ErrBAOAssociation)
		}

		// If the BAO is associated with an agent, it must be this agent.
		if !a.BAO.AgentID.Valid || a.BAO.AgentID.ULID != a.ID {
			return errors.Join(errors.ErrConstraint, errors.ErrBAOAgentReference)
		}

		if a.BAO.TaskID.Valid {
			return errors.Join(errors.ErrConstraint, errors.ErrBAOInvalidRef)
		}
	}

	if a.Name != "" && a.Slug == "" {
		err = errors.Join(err, errors.ErrEmptySlug)
	}

	return err
}
