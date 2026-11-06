package compass

import (
	"context"
	"fmt"
	"strings"

	"go.rtnl.ai/endeavor/pkg/config"
)

// historyRequiredOutput is every field the history release must return. Each one is
// needed to create the experiment (ported from refine_history.py REQUIRED_OUTPUT).
var historyRequiredOutput = []string{
	"name",
	"slug",
	"description",
	"input_modality",
	"output_modality",
	"model_id",
	"model_name",
	"rationale",
	"system_prompt",
	"user_prompt",
}

// historyTextOutput must be non-empty text. A blank value would create an experiment
// with nothing to show or test.
var historyTextOutput = []string{"name", "slug", "description", "rationale", "system_prompt", "user_prompt"}

// OfferedModel is a model the history release was allowed to choose from.
type OfferedModel struct {
	ID             string
	Name           string
	InputModality  []string
	OutputModality []string
}

// RefineHistory runs the history release. The payload is the agent, task, metrics,
// every experiment of the task (oldest first), and the available models. The release
// writes one whole new experiment rather than editing an existing one.
func (c *RefineClient) RefineHistory(ctx context.Context, cfg config.RefineConfig, payload map[string]any) (map[string]any, error) {
	return c.Run(ctx, cfg.HistoryAgent, cfg.HistoryTask, cfg.HistoryURL, payload)
}

// ValidateHistoryOutput checks the release output before anything is created. The
// model_id must be exactly one of the offered models, and that model must support
// every modality the new experiment uses. Near matches are never guessed.
func ValidateHistoryOutput(output map[string]any, offered []OfferedModel) error {
	var missing []string
	for _, key := range historyRequiredOutput {
		if _, ok := output[key]; !ok {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("history refinement output is missing: %v", missing)
	}

	for _, key := range historyTextOutput {
		if s, _ := output[key].(string); strings.TrimSpace(s) == "" {
			return fmt.Errorf("history refinement output has an empty %s", key)
		}
	}

	in, out := modalityList(output["input_modality"]), modalityList(output["output_modality"])
	if len(in) == 0 {
		return fmt.Errorf("history refinement output has no input_modality")
	}
	if len(out) == 0 {
		return fmt.Errorf("history refinement output has no output_modality")
	}

	modelID, _ := output["model_id"].(string)
	if modelID == "" {
		return fmt.Errorf("history refinement returned no model_id; a model from available_models is required")
	}

	var chosen *OfferedModel
	for i := range offered {
		if offered[i].ID == modelID {
			chosen = &offered[i]
			break
		}
	}
	if chosen == nil {
		return fmt.Errorf("model_id %q is not in available_models", modelID)
	}

	var uncovered []string
	uncovered = append(uncovered, missingFrom(in, chosen.InputModality)...)
	uncovered = append(uncovered, missingFrom(out, chosen.OutputModality)...)
	if len(uncovered) > 0 {
		return fmt.Errorf("model %q does not support the modalities %v", modelID, uncovered)
	}
	return nil
}

// modalityList reads a JSON array of strings from a decoded release output.
func modalityList(v any) []string {
	items, _ := v.([]any)
	out := make([]string, 0, len(items))
	for _, item := range items {
		if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
			out = append(out, s)
		}
	}
	return out
}

// missingFrom returns the wanted modalities that are not in have, ignoring case.
func missingFrom(want, have []string) (missing []string) {
	for _, w := range want {
		found := false
		for _, h := range have {
			if strings.EqualFold(w, h) {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, w)
		}
	}
	return missing
}
