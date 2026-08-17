package api

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models"
)

type OperationsMetrics struct {
	AgentCount      *int64  `json:"agent_count,omitempty"`
	TeamMemberCount *int64  `json:"team_member_count,omitempty"`
	APICost         float64 `json:"api_cost"`
	GenerationCount *int64  `json:"generation_count,omitempty"`
}

func NewOperationsMetrics(metrics *models.OperationMetrics) *OperationsMetrics {
	return &OperationsMetrics{
		AgentCount:      int64Ptr(metrics.AgentCount),
		TeamMemberCount: int64Ptr(metrics.TeamMemberCount),
		APICost:         metrics.APICost.Total(),
		GenerationCount: int64Ptr(metrics.GenerationCount),
	}
}

type UsageMetrics struct {
	EnergyCost   float64 `json:"energy_cost"`
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	TotalTokens  int64   `json:"total_tokens"`
}

func NewUsageMetrics(usage *models.Usage) *UsageMetrics {
	return &UsageMetrics{
		EnergyCost:   usage.EnergyCost.Total(),
		InputTokens:  usage.InputTokens.Total(),
		OutputTokens: usage.OutputTokens.Total(),
		TotalTokens:  usage.TotalTokens.Total(),
	}
}

type PerformanceMetrics struct {
	AvgLatency   float64       `json:"avg_latency,omitempty"`
	MinLatency   time.Duration `json:"min_latency,omitempty"`
	MaxLatency   time.Duration `json:"max_latency,omitempty"`
	TotalLatency time.Duration `json:"total_latency,omitempty"`
}

func (p *PerformanceMetrics) AvgLatencyMS() float64 {
	return p.AvgLatency / 1000000
}

func NewPerformanceMetrics(usage *models.Usage) *PerformanceMetrics {
	return &PerformanceMetrics{
		AvgLatency:   usage.Latency.Mean(),
		MinLatency:   usage.Latency.Minimum(),
		MaxLatency:   usage.Latency.Maximum(),
		TotalLatency: usage.Latency.Total(),
	}
}
