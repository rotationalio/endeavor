package api

import (
	"encoding/json"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Business Aligned Objective is a sub-document of the Agent or Task that represents
// the  business related objectives to align the Agent and Task with.
type BAO struct {
	Objectives string          `json:"objectives"`
	Status     enum.TaskStatus `json:"status"`
	KPIs       []*KPI          `json:"kpis"`
	EndUsers   []string        `json:"end_users"`
	Sponsor    *Sponsor        `json:"sponsor"`
	Created    time.Time       `json:"created"`
	Modified   time.Time       `json:"modified"`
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

// Convert the model to the API type
func NewBAO(b *models.BAO) (out *BAO, err error) {
	out = &BAO{
		Objectives: b.Objectives,
		Status:     b.Status,
		EndUsers:   b.EndUsers,
		Created:    b.Created,
		Modified:   b.Modified,
	}

	if len(b.KPIs) > 0 {
		out.KPIs = make([]*KPI, 0)
		if err = json.Unmarshal(b.KPIs, &out.KPIs); err != nil {
			return nil, err
		}
	}

	if len(b.Sponsor) > 0 {
		out.Sponsor = &Sponsor{}
		if err = json.Unmarshal(b.Sponsor, out.Sponsor); err != nil {
			return nil, err
		}
	}

	return out, nil
}

// Convert the API type to the model type
func (b *BAO) ToModel() (out *models.BAO, err error) {
	out = &models.BAO{
		BaseModel: models.BaseModel{
			Created:  b.Created,
			Modified: b.Modified,
		},
		Objectives: b.Objectives,
		Status:     b.Status,
		EndUsers:   b.EndUsers,
	}

	if len(b.KPIs) > 0 {
		if out.KPIs, err = json.Marshal(b.KPIs); err != nil {
			return nil, err
		}
	}

	if b.Sponsor != nil {
		if out.Sponsor, err = json.Marshal(b.Sponsor); err != nil {
			return nil, err
		}
	}

	return out, nil
}

// Validate the BAO input
func (b *BAO) Validate() (err error) {
	b.Objectives = strings.TrimSpace(b.Objectives)
	if b.Objectives == "" {
		err = ValidationError(err, MissingField("objectives"))
	}

	return err
}
