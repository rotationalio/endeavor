package compass

import (
	"context"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/config"
)

// JudgeUserName and JudgeUserEmail identify the user the judge's scores and comments
// are recorded under. The judge never acts as the person who ran it.
const (
	JudgeUserName  = "Compass"
	JudgeUserEmail = "compass@endeavor.local"
)

// JudgeResult is the judge's assessment of one generation.
type JudgeResult struct {
	Metrics  map[string]any
	Comments []string
}

// JudgeOutput is the parsed judge release output. Generations and metrics are keyed
// by ID, so the result can be saved without a lookup table.
type JudgeOutput struct {
	Generations map[string]JudgeResult
	Comments    []string // experiment-wide comments
}

// RunJudge runs the judge release (the Go port of judge.py). The payload is the agent,
// task, experiment, metrics, and generations to evaluate.
func (c *RefineClient) RunJudge(ctx context.Context, cfg config.RefineConfig, payload map[string]any) (map[string]any, error) {
	return c.Run(ctx, cfg.JudgeAgent, cfg.JudgeTask, cfg.JudgeURL, payload)
}

// ParseJudgeOutput reads the release output. It returns the problems found: every
// generation and metric in the input must be judged, and nothing unknown may appear.
// The returned output holds whatever could be read, so partial results can still be
// saved.
func ParseJudgeOutput(output map[string]any, generationIDs, metricIDs []string) (JudgeOutput, []string) {
	out := JudgeOutput{Generations: map[string]JudgeResult{}, Comments: stringList(output["comments"])}

	gens, ok := output["generations"].(map[string]any)
	if !ok {
		return out, []string{"'generations' is not an object"}
	}

	var problems []string
	known := make(map[string]struct{}, len(generationIDs))
	for _, id := range generationIDs {
		known[id] = struct{}{}
		raw, ok := gens[id].(map[string]any)
		if !ok {
			problems = append(problems, fmt.Sprintf("generation %s missing from output", id))
			continue
		}

		result := JudgeResult{Metrics: map[string]any{}, Comments: stringList(raw["comments"])}
		scores, _ := raw["metrics"].(map[string]any)
		for _, metricID := range metricIDs {
			value, ok := scores[metricID]
			if !ok {
				problems = append(problems, fmt.Sprintf("metric %s missing for generation %s", metricID, id))
				continue
			}
			result.Metrics[metricID] = value
		}
		out.Generations[id] = result
	}
	for id := range gens {
		if _, ok := known[id]; !ok {
			problems = append(problems, "unknown generation ID in output: "+id)
		}
	}
	return out, problems
}

func stringList(v any) []string {
	items, _ := v.([]any)
	out := make([]string, 0, len(items))
	for _, item := range items {
		if s, ok := item.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}
