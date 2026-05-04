package api

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
)

// Summary data for the Endeavor main dashboard.
type MainDashboardSummary struct {
	AgentCount      int64
	NewestAgents    []*Agent
	TeamMemberCount int64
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

// Convert the model to the API type
func NewMainDashboardSummary(s *models.MainDashboardSummary) (out *MainDashboardSummary, err error) {
	out = &MainDashboardSummary{
		AgentCount:      s.AgentCount,
		NewestAgents:    make([]*Agent, 0, len(s.NewestAgents)),
		TeamMemberCount: s.TeamMemberCount,
		APICost:         s.APICost,
		EnergyCost:      s.EnergyCost,
		GenerationCount: s.GenerationCount,
		InputTokens:     s.InputTokens,
		OutputTokens:    s.OutputTokens,
		TotalTokens:     s.TotalTokens,
		TotalLatency:    s.TotalLatency().Round(time.Second),
		MinLatency:      s.MinLatency().Round(time.Second),
		MaxLatency:      s.MaxLatency().Round(time.Second),
		AvgLatency:      s.AvgLatency().Round(time.Second),
	}

	for _, agent := range s.NewestAgents {
		var apiAgent *Agent
		if apiAgent, err = NewAgent(agent); err != nil {
			return nil, err
		}
		out.NewestAgents = append(out.NewestAgents, apiAgent)
	}

	return out, nil
}
