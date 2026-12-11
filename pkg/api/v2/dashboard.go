package api

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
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

type UsageInfo struct {
	EstimatedCost float64 `json:"estimated_cost"`
	EnergyCost    float64 `json:"energy_cost"`
	InputTokens   int64   `json:"input_tokens"`
	OutputTokens  int64   `json:"output_tokens"`
	TotalTokens   int64   `json:"total_tokens"`
	Generations   int64   `json:"generations"`
}

func (u *UsageInfo) CostPerGeneration() float64 {
	if u.Generations == 0 {
		return 0
	}
	return u.EstimatedCost / float64(u.Generations)
}

func NewUsageInfo(usage *models.Usage) *UsageInfo {
	return &UsageInfo{
		EstimatedCost: usage.APICost.Total(),
		EnergyCost:    usage.EnergyCost.Total(),
		InputTokens:   usage.InputTokens.Total(),
		OutputTokens:  usage.OutputTokens.Total(),
		TotalTokens:   usage.TotalTokens.Total(),
		Generations:   int64(usage.Invocations),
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

// UsageQuery defines query parameters for aggregated usage metrics.
type UsageQuery struct {
	Start   time.Time `json:"start" form:"start"`
	End     time.Time `json:"end" form:"end"`
	Period  string    `json:"period,omitempty" form:"period"`
	AgentID ulid.ULID `json:"agent_id,omitempty" form:"agent_id,parser=encoding.TextUnmarshaler"`
	TaskID  ulid.ULID `json:"task_id,omitempty" form:"task_id,parser=encoding.TextUnmarshaler"`
}

func (r *UsageQuery) Normalize() {
	if r.Start.IsZero() {
		r.Start = time.Now().AddDate(0, 0, -30)
	}

	if r.End.IsZero() {
		r.End = time.Now()
	}
}

// Usage period query presets.
const (
	UsagePeriod7   = "7"
	UsagePeriod30  = "30"
	UsagePeriod90  = "90"
	UsagePeriodYTD = "ytd"
)

func (r *UsageQuery) Validate() error {
	if r.Period != "" {
		return r.resolvePeriod()
	}

	r.Normalize()
	if r.Start.After(r.End) {
		return validation.Incorrect("start", "must be before end")
	}
	return nil
}

// resolvePeriod sets the inclusive UTC bounds for a preset and rejects explicit start or end dates.
func (r *UsageQuery) resolvePeriod() error {
	if !r.Start.IsZero() || !r.End.IsZero() {
		return validation.Incorrect("period", "cannot be combined with start or end")
	}

	year, month, day := time.Now().UTC().Date()
	today := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	switch r.Period {
	case UsagePeriod7:
		r.Start = today.AddDate(0, 0, -6)
	case UsagePeriod30:
		r.Start = today.AddDate(0, 0, -29)
	case UsagePeriod90:
		r.Start = today.AddDate(0, 0, -89)
	case UsagePeriodYTD:
		r.Start = time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC)
	default:
		return validation.Incorrect("period", "must be 7, 30, 90, or ytd")
	}
	r.End = today.AddDate(0, 0, 1).Add(-time.Nanosecond)
	return nil
}

// UsageMetricQuery defines query parameters for a specific metric.
type UsageMetricQuery struct {
	UsageQuery
	Metric enum.UsageMetric `json:"metric" form:"metric,parser=encoding.TextUnmarshaler"`
}

func (r *UsageMetricQuery) Normalize() {
	r.UsageQuery.Normalize()
}

func (r *UsageMetricQuery) Validate() (err error) {
	err = r.UsageQuery.Validate()

	if r.Metric == enum.UsageMetricUnknown {
		err = validation.Error(err, validation.Missing("metric"))
	}

	return err
}

type AgentUsage struct {
	UsageInfo
	ID    ulid.ULID `json:"id"`
	Name  string    `json:"name"`
	Share float64   `json:"share"`
}

// UsageMetrics contains aggregated usage metrics over a time period.
type UsageMetrics struct {
	UsageInfo
	Agents []*AgentUsage `json:"agents"`
	Charts []*ChartData  `json:"charts"`
}

type Series struct {
	Name string `json:"name"`
	Data []any  `json:"data"`
}

type ChartData struct {
	Name       string    `json:"name"`
	Series     []*Series `json:"series"`
	Categories []any     `json:"categories"`
}
