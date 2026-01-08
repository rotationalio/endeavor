package api

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models"
)

// Summary data for the Endeavor main dashboard.
type MainDashboardSummary struct {
	AgentCount      int
	NewestAgents    []*Agent
	APICost         float64 // USD
	EnergyCost      float64 // kWh
	GenerationCount int
	InputTokens     int
	OutputTokens    int
	TotalTokens     int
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
		APICost:         s.APICost,
		EnergyCost:      s.EnergyCost,
		GenerationCount: int(s.GenerationCount),
		InputTokens:     int(s.InputTokens),
		OutputTokens:    int(s.OutputTokens),
		TotalTokens:     int(s.TotalTokens),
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
