// Command generate-fixtures generates static fixtures for the server.
//
// Usage:
//
//  ENDEAVOR_FIXTURES_PATH='./fixtures'
//
//	go run ./dev/scripts/generate-fixtures

package main

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
)

const (
	FixturesPath             = "ENDEAVOR_FIXTURES_PATH"
	EnvironmentUsageMetrics  = "ENDEAVOR_FIXTURES_USAGE_METRICS"
	EnvironmentUsageActivity = "ENDEAVOR_FIXTURES_USAGE_ACTIVITY"
)

var (
	domains = []string{
		"legal",
		"financial",
		"marketing",
		"sales",
		"customer service",
		"technical support",
		"project management",
	}
	nouns = []string{
		"document",
		"image",
		"video",
		"audio",
		"text",
		"code",
		"data",
	}
	roles = []string{
		"writer",
		"editor",
		"reviewer",
		"proofreader",
		"translator",
		"summarizer",
		"analyzer",
	}
)

func randFloat64(min, max float64) float64 {
	return min + rand.Float64()*(max-min)
}

func randInt64(min, max int64) int64 {
	return min + rand.Int64N(max-min+1)
}

func randNumber(min, max any) any {
	switch min := min.(type) {
	case float64:
		return randFloat64(min, max.(float64))
	case int64:
		return randInt64(min, max.(int64))
	}
	panic("invalid number type")
}

func randName(choices [][]string) (out string) {
	parts := make([]string, len(choices))
	for _, choice := range choices {
		parts = append(parts, choice[rand.IntN(len(choice))])
	}
	return strings.TrimSpace(strings.Join(parts, " "))
}

func generateUsageInfo() (out *api.UsageInfo) {
	out = &api.UsageInfo{
		EstimatedCost: randFloat64(0, 100),
		EnergyCost:    randFloat64(0, 100),
		InputTokens:   randInt64(1e3, 1e6),
		OutputTokens:  randInt64(1e3, 1e6),
		Generations:   randInt64(0, 1000),
	}
	out.TotalTokens = out.InputTokens + out.OutputTokens
	return out
}

func generateAgentUsage() (out *api.AgentUsage) {
	return &api.AgentUsage{
		UsageInfo: *generateUsageInfo(),
		ID:        ulid.Make(),
		Name:      randName([][]string{domains, nouns, roles}),
	}
}

func generateUsageMetrics() (out *api.UsageMetrics) {
	info := &api.UsageInfo{
		EstimatedCost: randFloat64(0, 100),
		EnergyCost:    randFloat64(0, 100),
		InputTokens:   randInt64(1e3, 1e6),
		OutputTokens:  randInt64(1e3, 1e6),
		Generations:   randInt64(0, 1000),
	}
	info.TotalTokens = info.InputTokens + info.OutputTokens

	// Generate agent usages
	usages := make([]*api.AgentUsage, rand.IntN(10)+1)
	totalCost := 0.0
	for i := range usages {
		usages[i] = generateAgentUsage()
		totalCost += usages[i].UsageInfo.EstimatedCost
	}

	// Compute share
	for i := range usages {
		usages[i].Share = usages[i].UsageInfo.EstimatedCost / totalCost
	}

	return &api.UsageMetrics{
		UsageInfo: *info,
		Agents:    usages,
	}
}

func generateUsageActivity(name string, series []string, min, max any) (out *api.ChartData) {
	now := time.Now()
	out = &api.ChartData{
		Name: name,
	}

	for day := range 30 {
		date := now.AddDate(0, 0, -day)
		out.Categories = append(out.Categories, date.Format("2006-01-02"))
	}

	for _, name := range series {
		s := make([]any, len(out.Categories))
		for i := range s {
			s[i] = randNumber(min, max)
		}
		out.Series = append(out.Series, &api.Series{
			Name: name,
			Data: s,
		})
	}

	return out
}

func main() {
	path := mustEnv(FixturesPath)

	metrics := generateUsageMetrics()
	activities := map[string]*api.ChartData{
		enum.UsageMetricAPICost.String():     generateUsageActivity("API Cost", []string{"API Cost"}, float64(0), float64(100)),
		enum.UsageMetricEnergyCost.String():  generateUsageActivity("Energy Cost", []string{"Energy Cost"}, float64(0), float64(100)),
		enum.UsageMetricTokens.String():      generateUsageActivity("Tokens", []string{"Input", "Output"}, int64(1e3), int64(1e6)),
		enum.UsageMetricTotalTokens.String(): generateUsageActivity("Total Tokens", []string{"Total Tokens"}, int64(1e3), int64(1e6)),
		enum.UsageMetricGenerations.String(): generateUsageActivity("Generations", []string{"Generations"}, int64(0), int64(1000)),
	}

	if err := os.MkdirAll(path, 0755); err != nil {
		panic(err)
	}

	paths := map[string]string{
		EnvironmentUsageMetrics:  filepath.Join(path, "usage.json"),
		EnvironmentUsageActivity: filepath.Join(path, "activities.json"),
	}

	if err := writeJSON(paths[EnvironmentUsageMetrics], metrics); err != nil {
		panic(err)
	}

	if err := writeJSON(paths[EnvironmentUsageActivity], activities); err != nil {
		panic(err)
	}

	fmt.Println("Fixtures generated successfully")
	for key, path := range paths {
		fmt.Printf("%s=%s\n", key, path)
	}
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("environment variable is required but not set: %s", key))
	}
	return v
}

func writeJSON(path string, data any) error {
	json, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, json, 0644)
}
