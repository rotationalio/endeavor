package api

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/x/stats"
)

type Usage struct {
	DTO
	Invocations  uint64                          `json:"invocations"`
	Errors       uint64                          `json:"errors"`
	Latency      stats.Statistics[time.Duration] `json:"latency"`
	InputTokens  stats.Statistics[int64]         `json:"input_tokens"`
	OutputTokens stats.Statistics[int64]         `json:"output_tokens"`
	TotalTokens  stats.Statistics[int64]         `json:"total_tokens"`
	APICost      stats.Statistics[float64]       `json:"api_cost"`
	EnergyCost   stats.Statistics[float64]       `json:"energy_cost,omitzero"`
}

func (u *Usage) AvgLatencyMS() float64 {
	return u.Latency.Mean() / 1000000
}

// ErrorRate returns the percentage (0-100) of invocations that resulted in an
// error. It returns 0 if there have been no invocations.
func (u *Usage) ErrorRate() float64 {
	if u.Invocations == 0 {
		return 0
	}
	return float64(u.Errors) / float64(u.Invocations) * 100
}

//=============================================================================
// Usage Constructors
//=============================================================================

func NewUsage(u *models.Usage) *Usage {
	if u == nil {
		return nil
	}

	out := &Usage{
		DTO:          DTO{ID: u.ID, Created: u.Created.Time(), Modified: u.Modified.Time()},
		Invocations:  u.Invocations,
		Errors:       u.Errors,
		Latency:      u.Latency,
		InputTokens:  u.InputTokens,
		OutputTokens: u.OutputTokens,
		TotalTokens:  u.TotalTokens,
		APICost:      u.APICost,
		EnergyCost:   u.EnergyCost,
	}

	return out
}
