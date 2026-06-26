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

// EqualAgent compares two agent rows for equality.
func EqualAgent(a, b *models.Agent) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.ID == b.ID &&
		a.Name == b.Name &&
		a.Description == b.Description &&
		a.Slug == b.Slug &&
		EqualNullULID(a.BAOID, b.BAOID) &&
		EqualNullULID(a.UsageID, b.UsageID) &&
		EqualBAO(a.BAO, b.BAO) &&
		EqualAgentInfo(a.Info, b.Info) &&
		EqualTime(a.Created, b.Created) &&
		EqualTime(a.Modified, b.Modified)
}

// EqualAgentInfo compares two agent info rows for equality.
func EqualAgentInfo(a, b *models.AgentInfo) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.TaskCount == b.TaskCount &&
		a.DeployedTaskCount == b.DeployedTaskCount &&
		a.TokenCount == b.TokenCount &&
		a.TotalCost == b.TotalCost
}
