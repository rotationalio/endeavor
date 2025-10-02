package api

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
)

// Business Aligned Objective is a sub-document of the Agent or Task that represents
// the  business related objectives to align the Agent and Task with.
type BAO struct {
	Objective string          `json:"objective"`
	Status    enum.TaskStatus `json:"status"`
	KPIs      []*KPI          `json:"kpis"`
	EndUsers  []string        `json:"end_users"`
	Sponsor   *Sponsor        `json:"sponsor"`
	Created   time.Time       `json:"created"`
	Modified  time.Time       `json:"modified"`
}

type KPI struct {
	Criteria string          `json:"criteria"`
	Status   enum.TaskStatus `json:"status"`
}

type Sponsor struct {
	UserID ulid.ULID `json:"user_id,omitempty"`
	Name   string    `json:"name"`
	Email  string    `json:"email"`
}
