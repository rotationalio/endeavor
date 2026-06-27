package api

import (
	"encoding/json"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Business Aligned Objectives (BAOs) are used to align the agent with non-technical
// goals and metrics. BAOs are used by users to determine if the agent is delivering
// value and also used to help Compass make better suggestions and generations.
type BAO struct {
	ID         ulid.ULID       `json:"id"`                    // Unique identifier for the BAO
	AgentID    ulid.ULID       `json:"agent_id,omitempty"`    // The ID of the agent this BAO belongs to (if any)
	TaskID     ulid.ULID       `json:"task_id,omitempty"`     // The ID of the task this BAO belongs to (if any)
	WorkflowID ulid.ULID       `json:"workflow_id,omitempty"` // The ID of the workflow this BAO belongs to (if any)
	Objectives string          `json:"objectives"`            // The business aligned objective
	KPIs       json.RawMessage `json:"kpis"`                  // Key performance indicators to measure success
	EndUsers   []string        `json:"end_users"`             // Description of the end users or customers
	Sponsor    json.RawMessage `json:"sponsor"`               // The sponsor or stakeholder for this objective
	Created    time.Time       `json:"created"`               // Creation timestamp
	Modified   time.Time       `json:"modified"`              // Last modification timestamp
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

//=============================================================================
// BAO Constructors
//=============================================================================

func NewBAO(b *models.BAO) *BAO {
	if b == nil {
		return nil
	}

	out := &BAO{
		ID:         b.ID,
		AgentID:    ulidValue(b.AgentID),
		TaskID:     ulidValue(b.TaskID),
		WorkflowID: ulidValue(b.WorkflowID),
		Objectives: b.Objectives,
		KPIs:       jsonValue(b.KPIs),
		Sponsor:    jsonValue(b.Sponsor),
		EndUsers:   stringArrayValue(b.EndUsers),
		Created:    b.Created.Time(),
		Modified:   b.Modified.Time(),
	}

	return out
}

//=============================================================================
// BAO Conversions
//=============================================================================

func (b *BAO) Normalize() {
	if b == nil {
		return
	}

	b.Objectives = strings.TrimSpace(b.Objectives)
}

func (b *BAO) Model() (*models.BAO, error) {
	if b == nil {
		return nil, nil
	}

	b.Normalize()

	out := &models.BAO{
		BaseModel:  tidal.BaseModel{ID: b.ID, Created: fields.Time(b.Created), Modified: fields.Time(b.Modified)},
		Objectives: b.Objectives,
		KPIs:       nullJSON(b.KPIs),
		EndUsers:   nullStringArray(b.EndUsers),
		Sponsor:    nullJSON(b.Sponsor),
	}

	return out, nil
}

//=============================================================================
// BAO Validation
//=============================================================================

func (b *BAO) Validate(create bool) (err error) {
	if b == nil {
		return nil
	}

	b.Normalize()

	if create && !b.ID.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("id"))
	}

	if !create && b.ID.IsZero() {
		err = errors.ValidationError(err, errors.MissingField("id"))
	}

	if !b.Created.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("created"))
	}

	if !b.Modified.IsZero() {
		err = errors.ValidationError(err, errors.ReadOnlyField("modified"))
	}

	if b.Objectives == "" {
		err = errors.ValidationError(err, errors.MissingField("objectives"))
	}

	return err
}
