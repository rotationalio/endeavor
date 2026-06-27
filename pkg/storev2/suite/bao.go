package suite

import (
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// NewBAO returns a BAO row for conformance tests.
func NewBAO() *models.BAO {
	return &models.BAO{
		AgentID:    ulid.NullULID{ULID: AgentID, Valid: true},
		Objectives: "Conformance objective",
		KPIs:       fields.NullJSONB{JSONB: fields.JSONB(`{"latency":"p95"}`), Valid: true},
		EndUsers:   fields.NullStringArray{StringArray: fields.StringArray{"operators"}, Valid: true},
		Sponsor:    fields.NullJSONB{JSONB: fields.JSONB(`{"team":"platform"}`), Valid: true},
	}
}

// UpdateBAO mutates a BAO row for update roundtrip tests.
func UpdateBAO(b *models.BAO) {
	b.Objectives = "Updated conformance objective"
	b.KPIs = fields.NullJSONB{JSONB: fields.JSONB(`{"latency":"p99"}`), Valid: true}
	b.EndUsers = fields.NullStringArray{StringArray: fields.StringArray{"reviewers"}, Valid: true}
	b.Sponsor = fields.NullJSONB{JSONB: fields.JSONB(`{"team":"research"}`), Valid: true}
}
