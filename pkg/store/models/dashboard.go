package models

import (
	"database/sql"

	"go.rtnl.ai/tidal"
	"go.rtnl.ai/x/stats"
)

// OperationMetrics represent global counts across all agents and team members.
type OperationMetrics struct {
	AgentCount      sql.NullInt64
	TeamMemberCount sql.NullInt64
	APICost         stats.Statistics[float64]
	GenerationCount sql.NullInt64
}

func (m *OperationMetrics) Scan(scanner tidal.Scanner) error {
	return scanner.Scan(
		&m.AgentCount,
		&m.TeamMemberCount,
		&m.GenerationCount,
		&m.APICost,
	)
}
