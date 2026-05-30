package models

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/fields"
	"go.rtnl.ai/ulid"
)

type BAO struct {
	BaseModel
	AgentID    ulid.NullULID   // The ID of the agent this BAO belongs to (if any)
	TaskID     ulid.NullULID   // The ID of the task this BAO belongs to (if any)
	Objectives string          // The business aligned objective
	Status     enum.TaskStatus // The status of the objective (e.g. proposed, in-progress, completed)
	KPIs       fields.JSONB    // Key performance indicators to measure success
	EndUsers   []string        // Description of the end users or customers
	Sponsor    fields.JSONB    // The sponsor or stakeholder for this objective
}
