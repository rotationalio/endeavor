package api

import (
	"encoding/json"
	"strings"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// Business Aligned Objectives (BAOs) are used to align the agent with non-technical
// goals and metrics. BAOs are used by users to determine if the agent is delivering
// value and also used to help Compass make better suggestions and generations.
type BAO struct {
	DTO                   // Shared readonly fields for v2 payloads
	Objectives string     `json:"objectives"`          // The business aligned objective
	KPIs       NestedJSON `json:"kpis,omitempty"`      // Key performance indicators to measure success
	EndUsers   []string   `json:"end_users,omitempty"` // Description of the end users or customers
	Sponsor    NestedJSON `json:"sponsor,omitempty"`   // The sponsor or stakeholder for this objective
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
		DTO:        DTO{ID: b.ID, Created: b.Created.Time(), Modified: b.Modified.Time()},
		Objectives: b.Objectives,
		KPIs:       jsonValue(b.KPIs),
		Sponsor:    jsonValue(b.Sponsor),
		EndUsers:   stringArrayValue(b.EndUsers),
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

func (b *BAO) Validate(method string) (err error) {
	if b == nil {
		return nil
	}

	b.Normalize()
	err = b.DTO.Validate(method)

	if b.Objectives == "" {
		err = errors.ValidationError(err, errors.MissingField("objectives"))
	}

	return err
}

func (b *BAO) IsZero() bool {
	return b == nil || (b.Objectives == "" &&
		b.KPIs.IsZero() &&
		len(b.EndUsers) == 0 &&
		b.Sponsor.IsZero())
}

//=============================================================================
// API helpers
//=============================================================================

// Decode KPIs from the JSON array to the API struct.
func (b *BAO) DedcodeKPIs() []KPI {
	if b.KPIs.IsZero() {
		return nil
	}

	var kpis []KPI
	if err := json.Unmarshal(b.KPIs, &kpis); err != nil {
		return nil
	}
	return kpis
}

// Decode Sponsor from the JSON object to the API struct.
func (b *BAO) DecodeSponsor() *Sponsor {
	if b.Sponsor.IsZero() {
		return nil
	}

	var sponsor Sponsor
	if err := json.Unmarshal(b.Sponsor, &sponsor); err != nil {
		return nil
	}
	return &sponsor
}
