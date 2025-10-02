package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

type BAO struct {
	BaseModel
	AgentID   ulid.NullULID   // The ID of the agent this BAO belongs to (if any)
	TaskID    ulid.NullULID   // The ID of the task this BAO belongs to (if any)
	Objective string          // The business aligned objective
	Status    enum.TaskStatus // The status of the objective (e.g. proposed, in-progress, completed)
	KPIs      sql.NullByte    // Key performance indicators to measure success
	EndUsers  []string        // Description of the end users or customers
	Sponsor   sql.NullByte    // The sponsor or stakeholder for this objective
}

var _ Model = (*BAO)(nil)

//===========================================================================
// Database Methods
//===========================================================================

func (b *BAO) Scan(scanner Scanner) error {
	return scanner.Scan(
		&b.ID,
		&b.Created,
		&b.Modified,
	)
}

func (b *BAO) Params() []any {
	return []any{
		b.ID,
		b.Created,
		b.Modified,
	}
}

func (b *BAO) UpdateParams() []any {
	return []any{
		b.Modified,
		b.ID,
	}
}

func (b *BAO) Prepare() (created bool, err error) {
	created, err = b.BaseModel.Prepare()
	if b.AgentID.ULID.IsZero() && b.TaskID.ULID.IsZero() {
		err = errors.Join(err, errors.ErrMissingAssociation)
	}
	return created, err
}
