package suite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/ulid"
)

// NewAgent returns an agent row for conformance tests.
func NewAgent() *models.Agent {
	return &models.Agent{
		Name:        "Conformance Agent",
		Description: sql.NullString{String: "Conformance agent description", Valid: true},
		UsageID:     ulid.NullULID{},
	}
}

// UpdateAgent mutates an agent row for update roundtrip tests.
func UpdateAgent(a *models.Agent) {
	a.Name = "Updated Conformance Agent"
	a.Description = sql.NullString{String: "Updated conformance agent description", Valid: true}
	a.Slug = "updated-conformance-agent"
}
