package models

import (
	"time"

	"go.rtnl.ai/x/stats"
)

// Usage represents the usage information for a single task invocation.
// Usage is generally embedded in the model it is related to.
type Usage struct {
	Latency      time.Duration
	InputTokens  int64
	OutputTokens int64
	TotalTokens  int64
	APICost      float64
	EnergyCost   float64
}

// UsageSummary represents the aggregate usage information across multiple task
// invocations. Usually associated with a task or task version and are embedded.
type UsageSummary struct {
	Invocations  int64
	Latency      stats.Statistics[time.Duration]
	InputTokens  stats.Statistics[int64]
	OutputTokens stats.Statistics[int64]
	TotalTokens  stats.Statistics[int64]
	APICost      stats.Statistics[float64]
	EnergyCost   stats.Statistics[float64]
}
