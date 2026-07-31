package models

import (
	"database/sql"
	"fmt"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/slugify"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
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
	Name        string         // Name of the agent
	Slug        string         // Slug for reference in URLs
	Description sql.NullString // Brief description of the agent
	BAOID       ulid.NullULID  // The ID of the business aligned objective (if any)
	UsageID     ulid.NullULID  // The ID of the cached usage aggregate for this agent

	// Associations
	BAO   *BAO       // Business Aligned Objective (if any)
	Info  *AgentInfo // Aggregated information about the agent
	Usage *Usage     // Cached usage aggregate for this agent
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

var agentFields = [8]string{
	"id",
	"name",
	"description",
	"slug",
	"bao_id",
	"usage_id",
	"created",
	"modified",
}

var agentSummaryFields = [7]string{
	"id",
	"name",
	"description",
	"slug",
	"bao_id",
	"created",
	"modified",
}

// Scan expects not only the fields from the agents table but also the per-agent
// aggregations such as the number of tasks, deployed tasks, tokens, and costs.
func (a *Agent) Scan(op tidal.Operation, scanner tidal.Scanner) error {
	switch op {
	case tidal.List:
		return scanner.Scan(
			&a.ID,
			&a.Name,
			&a.Description,
			&a.Slug,
			&a.BAOID,
			&a.Created,
			&a.Modified,
		)
	default:
		return scanner.Scan(
			&a.ID,
			&a.Name,
			&a.Description,
			&a.Slug,
			&a.BAOID,
			&a.UsageID,
			&a.Created,
			&a.Modified,
		)
	}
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
			{Name: "usage_id", Value: a.UsageID},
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

	return joinValidation(err,
		requireSlugWhenName(a.Name, a.Slug),
	)
}

//=============================================================================
// Equality and Comparison
//=============================================================================

// Equal reports whether two AgentInfo values have the same aggregated fields.
// Nil receivers are handled: two nil pointers are equal, nil != non-nil.
func (ai *AgentInfo) Equal(other *AgentInfo) bool {
	if ai == nil || other == nil {
		return ai == other
	}
	return ai.TaskCount == other.TaskCount &&
		ai.DeployedTaskCount == other.DeployedTaskCount &&
		ai.TokenCount == other.TokenCount &&
		ai.TotalCost == other.TotalCost
}

// Compare provides a stable total ordering over all persisted Agent fields,
// excluding in-memory association fields (BAO, Info).
func (a *Agent) Compare(other *Agent) int {
	if a == nil || other == nil {
		if a == other {
			return 0
		}
		if a == nil {
			return -1
		}
		return 1
	}

	if c := a.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := strings.Compare(a.Name, other.Name); c != 0 {
		return c
	}
	if c := strings.Compare(a.Slug, other.Slug); c != 0 {
		return c
	}
	if c := CompareNullString(a.Description, other.Description); c != 0 {
		return c
	}
	if c := CompareNullULID(a.BAOID, other.BAOID); c != 0 {
		return c
	}
	if c := CompareNullULID(a.UsageID, other.UsageID); c != 0 {
		return c
	}
	if c := a.Created.Compare(other.Created); c != 0 {
		return c
	}
	return a.Modified.Compare(other.Modified)
}

// Equal reports whether two Agent values are field-for-field identical,
// excluding in-memory association fields (BAO, Info).
func (a *Agent) Equal(other *Agent) bool {
	if a == nil || other == nil {
		return a == other
	}
	return a.Compare(other) == 0
}

//============================================================================
// Resource and Identifiers
//============================================================================

func (a *Agent) Resource() resource.Resource {
	return resource.Agent
}

func (a *Agent) Identifiers() []sql.NamedArg {
	if !a.ID.IsZero() {
		return []sql.NamedArg{
			{Name: "id", Value: a.ID},
		}
	}

	if a.Slug != "" {
		return []sql.NamedArg{
			{Name: "slug", Value: a.Slug},
		}
	}

	// Store should return an error if no identifier is provided.
	return nil
}

func (a *Agent) SetIdentifier(id any) {
	switch id := id.(type) {
	case ulid.ULID:
		a.ID = id
	case string:
		a.Slug = id
	default:
		panic(fmt.Sprintf("invalid identifier type: %T", id))
	}
}
