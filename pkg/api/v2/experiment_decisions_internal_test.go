package api

import (
	"testing"

	"github.com/stretchr/testify/require"

	"go.rtnl.ai/horizon/modality"
)

// A decisions experiment's prompts are only complete once the system prompt is valid decisions JSON.
func TestSectionCompletePromptsDecisions(t *testing.T) {
	prompts := func(system string) []*Prompt {
		return []*Prompt{{Index: 0, Template: system}, {Index: 1, Template: "{{ .context }}"}}
	}

	tests := []struct {
		name     string
		modality modality.Modality
		system   string
		complete bool
	}{
		{"TextAnyPrompt", modality.Text, "You are helpful.", true},
		{"DecisionsQuestions", modality.Decisions, `{"questions":{"is_bug":{"type":"noul","instructions":"Is this a defect?"}}}`, true},
		{"DecisionsFields", modality.Decisions, `{"fields":{"name":{"type":"text"}},"reference_date":"2026-11-09"}`, true},
		{"DecisionsChoice", modality.Decisions, `{"questions":{"tone":{"type":"choice","criteria":{"angry":"upset"}}}}`, true},
		{"DecisionsPlainText", modality.Decisions, "You are helpful.", false},
		{"DecisionsEmptySpec", modality.Decisions, `{}`, false},
		{"DecisionsUnknownKey", modality.Decisions, `{"question":{}}`, false},
		{"DecisionsChoiceNoCriteria", modality.Decisions, `{"questions":{"tone":{"type":"choice"}}}`, false},
		{"DecisionsListNoItems", modality.Decisions, `{"fields":{"tags":{"type":"list"}}}`, false},
		{"DecisionsBlank", modality.Decisions, "  ", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &Experiment{OutputModality: tt.modality, Prompts: prompts(tt.system)}
			require.Equal(t, tt.complete, e.sectionComplete(FormSectionPrompts))
		})
	}
}
