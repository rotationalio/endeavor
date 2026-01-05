package models

import (
	"time"
)

// Summary data for various dashboards aggregated from [Generation] data.
type DashboardSummary struct {
	APICost         float64 // USD
	EnergyCost      float64 // kWh
	GenerationCount int64
	InputTokens     int64
	OutputTokens    int64
	TotalTokens     int64
	TotalLatency    time.Duration
	MinLatency      time.Duration
	MaxLatency      time.Duration
	AvgLatency      time.Duration
}

// Summary data for the Endeavor main dashboard.
type MainDashboardSummary struct {
	DashboardSummary

	TotalAgents  int64
	NewestAgents []*DashboardSummaryAgent
}

// Minimal fields necessary for displaying a small list of [Agent]s with links.
type DashboardSummaryAgent struct {
	Name string
	Slug string
}
