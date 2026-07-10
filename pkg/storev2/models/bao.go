package models

import (
	"database/sql"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Business Aligned Objectives (BAOs) are used to align the agent with non-technical
// goals and metrics. BAOs are used by users to determine if the agent is delivering
// value and also used to help Compass make better suggestions and generations.
type BAO struct {
	tidal.BaseModel
	AgentID    ulid.NullULID          // The ID of the agent this BAO belongs to (if any)
	TaskID     ulid.NullULID          // The ID of the task this BAO belongs to (if any)
	WorkflowID ulid.NullULID          // The ID of the workflow this BAO belongs to (if any)
	Objectives string                 // The business aligned objective
	KPIs       fields.NullJSONB       // Key performance indicators to measure success
	EndUsers   fields.NullStringArray // Description of the end users or customers
	Sponsor    fields.NullJSONB       // The sponsor or stakeholder for this objective
}

var (
	_ tidal.Model     = (*BAO)(nil)
	_ tidal.Validator = (*BAO)(nil)
)

//===========================================================================
// Model Methods
//===========================================================================

var baoFields = [10]string{
	"id",
	"agent_id",
	"task_id",
	"workflow_id",
	"objectives",
	"kpis",
	"end_users",
	"sponsor",
	"created",
	"modified",
}

func (b *BAO) Scan(op tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&b.ID,
		&b.AgentID,
		&b.TaskID,
		&b.WorkflowID,
		&b.Objectives,
		&b.KPIs,
		&b.EndUsers,
		&b.Sponsor,
		&b.Created,
		&b.Modified,
	)
}

func (b *BAO) Fields(op tidal.Operation) []string {
	return baoFields[:]
}

func (b *BAO) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "id", Value: b.ID},
			{Name: "objectives", Value: b.Objectives},
			{Name: "kpis", Value: b.KPIs},
			{Name: "end_users", Value: b.EndUsers},
			{Name: "sponsor", Value: b.Sponsor},
			{Name: "modified", Value: b.Modified},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: b.ID},
			{Name: "agent_id", Value: b.AgentID},
			{Name: "task_id", Value: b.TaskID},
			{Name: "workflow_id", Value: b.WorkflowID},
			{Name: "objectives", Value: b.Objectives},
			{Name: "kpis", Value: b.KPIs},
			{Name: "end_users", Value: b.EndUsers},
			{Name: "sponsor", Value: b.Sponsor},
			{Name: "created", Value: b.Created},
			{Name: "modified", Value: b.Modified},
		}
	}
}

func (b *BAO) Validate(op tidal.Operation) (err error) {
	if op != tidal.Create {
		return nil
	}

	// Owner can be: Agent OR Task OR Workflow, but not multiple (3 way XOR).
	hasAgent := b.AgentID.Valid && !b.AgentID.ULID.IsZero()
	hasTask := b.TaskID.Valid && !b.TaskID.ULID.IsZero()
	hasWorkflow := b.WorkflowID.Valid && !b.WorkflowID.ULID.IsZero()

	ownerCount := 0
	if hasAgent {
		ownerCount++
	}
	if hasTask {
		ownerCount++
	}
	if hasWorkflow {
		ownerCount++
	}

	if ownerCount != 1 {
		return errors.Join(err, errors.ErrBAOInvalidRef)
	}
	return nil
}

//=============================================================================
// Equality
//=============================================================================

// Compare provides a stable total ordering over all persisted BAO fields.
func (b *BAO) Compare(other *BAO) int {
	if b == nil || other == nil {
		if b == other {
			return 0
		}
		if b == nil {
			return -1
		}
		return 1
	}

	if c := b.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := CompareNullULID(b.AgentID, other.AgentID); c != 0 {
		return c
	}
	if c := CompareNullULID(b.TaskID, other.TaskID); c != 0 {
		return c
	}
	if c := CompareNullULID(b.WorkflowID, other.WorkflowID); c != 0 {
		return c
	}
	if c := strings.Compare(b.Objectives, other.Objectives); c != 0 {
		return c
	}
	if c := CompareNullJSONB(b.KPIs, other.KPIs); c != 0 {
		return c
	}
	if c := CompareNullStringArray(b.EndUsers, other.EndUsers); c != 0 {
		return c
	}
	if c := CompareNullJSONB(b.Sponsor, other.Sponsor); c != 0 {
		return c
	}
	if c := b.Created.Compare(other.Created); c != 0 {
		return c
	}
	return b.Modified.Compare(other.Modified)
}

// Equal reports whether two BAO values are field-for-field identical.
func (b *BAO) Equal(other *BAO) bool {
	if b == nil || other == nil {
		return b == other
	}
	return b.BaseModel.Equal(other.BaseModel) &&
		CompareNullULID(b.AgentID, other.AgentID) == 0 &&
		CompareNullULID(b.TaskID, other.TaskID) == 0 &&
		CompareNullULID(b.WorkflowID, other.WorkflowID) == 0 &&
		b.Objectives == other.Objectives &&
		b.KPIs.Equal(other.KPIs) &&
		b.EndUsers.Equal(other.EndUsers) &&
		b.Sponsor.Equal(other.Sponsor)
}

//============================================================================
// Resource
//============================================================================

func (b *BAO) Resource() resource.Resource {
	return resource.BAO
}
