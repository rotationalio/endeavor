package models

import (
	"database/sql"

	"github.com/lib/pq"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

type BAO struct {
	tidal.BaseModel
	AgentID    ulid.NullULID   // The ID of the agent this BAO belongs to (if any)
	TaskID     ulid.NullULID   // The ID of the task this BAO belongs to (if any)
	Objectives string          // The business aligned objective
	Status     enum.TaskStatus // The status of the objective (e.g. proposed, in-progress, completed)
	KPIs       fields.JSONB    // Key performance indicators to measure success
	EndUsers   []string        // Description of the end users or customers
	Sponsor    fields.JSONB    // The sponsor or stakeholder for this objective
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
	"objectives",
	"status",
	"kpis",
	"end_users",
	"sponsor",
	"created",
	"modified",
}

func (b *BAO) Scan(op tidal.Operation, scanner tidal.Scanner) error {
	arr := pq.StringArray{}
	if err := scanner.Scan(
		&b.ID,
		&b.AgentID,
		&b.TaskID,
		&b.Objectives,
		&b.Status,
		&b.KPIs,
		&arr,
		&b.Sponsor,
		&b.Created,
		&b.Modified,
	); err != nil {
		return err
	}

	b.EndUsers = []string(arr)
	return nil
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
			{Name: "status", Value: b.Status},
			{Name: "kpis", Value: b.KPIs},
			{Name: "end_users", Value: pq.Array(b.EndUsers)},
			{Name: "sponsor", Value: b.Sponsor},
			{Name: "modified", Value: b.Modified},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: b.ID},
			{Name: "agent_id", Value: b.AgentID},
			{Name: "task_id", Value: b.TaskID},
			{Name: "objectives", Value: b.Objectives},
			{Name: "status", Value: b.Status},
			{Name: "kpis", Value: b.KPIs},
			{Name: "end_users", Value: pq.Array(b.EndUsers)},
			{Name: "sponsor", Value: b.Sponsor},
			{Name: "created", Value: b.Created},
			{Name: "modified", Value: b.Modified},
		}
	}
}

func (b *BAO) Validate(op tidal.Operation) (err error) {
	if op == tidal.Create && b.AgentID.ULID.IsZero() && b.TaskID.ULID.IsZero() {
		err = errors.Join(err, errors.ErrMissingAssociation)
	}
	return err
}
