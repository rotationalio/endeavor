package models

import (
	"time"
)

// Summary data aggregated from [Generation] metrics.
type DashboardSummary struct {
	APICost         float64 // USD
	EnergyCost      float64 // kWh
	GenerationCount int64
	InputTokens     int64
	OutputTokens    int64
	TotalTokens     int64

	totalLatency int64 // See: [DashboardSummary.TotalLatency]
	minLatency   int64 // See: [DashboardSummary.MinLatency]
	maxLatency   int64 // See: [DashboardSummary.MaxLatency]
	avgLatency   int64 // See: [DashboardSummary.AvgLatency]
}

func (d *DashboardSummary) TotalLatency() time.Duration {
	return time.Duration(d.totalLatency)
}

func (d *DashboardSummary) MinLatency() time.Duration {
	return time.Duration(d.minLatency)
}

func (d *DashboardSummary) MaxLatency() time.Duration {
	return time.Duration(d.maxLatency)
}

func (d *DashboardSummary) AvgLatency() time.Duration {
	return time.Duration(d.avgLatency)
}

// Summary data for the Endeavor main dashboard.
type MainDashboardSummary struct {
	DashboardSummary

	AgentCount      int64
	NewestAgents    []*Agent
	TeamMemberCount int64
}

//===========================================================================
// Database Methods
//===========================================================================

func (d *MainDashboardSummary) Scan(scanner Scanner) error {
	return scanner.Scan(
		&d.APICost,
		&d.EnergyCost,
		&d.GenerationCount,
		&d.InputTokens,
		&d.OutputTokens,
		&d.TotalTokens,
		&d.totalLatency,
		&d.minLatency,
		&d.maxLatency,
		&d.avgLatency,
	)
}
