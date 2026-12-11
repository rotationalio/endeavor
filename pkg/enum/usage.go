package enum

//go:generate enumify -names usageMetricNames

type UsageMetric uint8

const (
	UsageMetricUnknown UsageMetric = iota
	UsageMetricAPICost
	UsageMetricEnergyCost
	UsageMetricTokens
	UsageMetricTotalTokens
	UsageMetricGenerations
	UsageMetricInputTokens
	UsageMetricOutputTokens
)

var UsageMetricNames = []string{
	"unknown",
	"api_cost",
	"energy_cost",
	"tokens",
	"total_tokens",
	"generations",
	"input_tokens",
	"output_tokens",
}
