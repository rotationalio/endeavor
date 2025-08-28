package web

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
)

func TestGetIntials(t *testing.T) {
	tests := []struct {
		name     string
		expected string
	}{
		{
			name:     "Allie Quigley",
			expected: "AQ",
		},
		{
			name:     "Allie",
			expected: "A",
		},
		{
			name:     "Allie van Quigley",
			expected: "AVQ",
		},
		{
			name:     "",
			expected: "",
		},
	}
	for i, tc := range tests {
		t.Run(fmt.Sprintf("Test Case %d", i), func(t *testing.T) {
			initials := getinitials(tc.name)

			if initials != tc.expected {
				t.Errorf("expected %s, got %s", tc.expected, initials)
			}

		})
	}
}

func TestStatusColor(t *testing.T) {
	tests := []struct {
		status   string
		expected BadgeColor
		err      error
	}{
		{
			status:   "",
			expected: BadgeColorUnknown,
		},
		{
			status:   "unknown",
			expected: BadgeColorUnknown,
		},
		{
			status:   "draft",
			expected: BadgeColorDraft,
		},
		{
			status:   "ready",
			expected: BadgeColorReady,
		},
		{
			status:   "running",
			expected: BadgeColorRunning,
		},
		{
			status:   "awaiting evaluation",
			expected: BadgeColorAwaiting,
		},
		{
			status:   "partially evaluated",
			expected: BadgeColorPartial,
		},
		{
			status:   "completed",
			expected: BadgeColorCompleted,
		},
		{
			status:   "archived",
			expected: BadgeColorArchived,
		},
		{
			status: "invalid",
			err:    fmt.Errorf("invalid status format: %q", "invalid"),
		},
	}
	for i, tc := range tests {
		t.Run(fmt.Sprintf("Test Case %d", i), func(t *testing.T) {
			color, err := statuscolor(tc.status)

			if tc.err != nil {
				require.Error(t, err)
				require.Equal(t, tc.err.Error(), err.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, color)
			}

		})
	}
}

func TestMetricIcon(t *testing.T) {
	tests := []struct {
		mt       string
		expected enum.MetricIcon
		err      error
	}{
		{
			mt:       enum.MetricTypeBoolean.String(),
			expected: enum.MetricIconBoolean,
		},
		{
			mt:       enum.MetricTypeThreePointLikert.String(),
			expected: enum.MetricIconThreePointLikert,
		},
		{
			mt:       enum.MetricTypeFivePointLikert.String(),
			expected: enum.MetricIconFivePointLikert,
		},
		{
			mt:       enum.MetricTypeNumeric.String(),
			expected: enum.MetricIconNumeric,
		},
		{
			mt:       enum.MetricTypeFreeText.String(),
			expected: enum.MetricIconFreeText,
		},
		{
			mt:       "invalid",
			expected: enum.MetricIconUnknown,
			err:      fmt.Errorf("invalid metric type: %q", "invalid"),
		},
	}
	for i, tc := range tests {
		t.Run(fmt.Sprintf("Test Case %d", i), func(t *testing.T) {
			icon, err := enum.Icon(tc.mt)

			if tc.err != nil {
				require.Error(t, err)
				require.Equal(t, tc.err.Error(), err.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, icon)
			}
		})
	}
}

func TestTemplateDict(t *testing.T) {
	tests := []struct {
		values   []interface{}
		expected map[string]interface{}
	}{
		{
			values: []interface{}{"name", "John", "age", 30},
			expected: map[string]interface{}{
				"name": "John",
				"age":  30,
			},
		},
		{
			values: []interface{}{"name", "document_1", "type", "pdf"},
			expected: map[string]interface{}{
				"name": "document_1",
				"type": "pdf",
			},
		},
		{
			values: []interface{}{"template_name", "template[0][name][template_1]", "template_type", "go", "template_description", "template_description_1"},
			expected: map[string]interface{}{
				"template_name":        "template[0][name][template_1]",
				"template_type":        "go",
				"template_description": "template_description_1",
			},
		},
		{
			values: []interface{}{"name", "", "type", ""},
			expected: map[string]interface{}{
				"name": "",
				"type": "",
			},
		},
		{
			values:   nil,
			expected: map[string]interface{}{},
		},
	}

	for i, tc := range tests {
		t.Run(fmt.Sprintf("Test Case %d", i), func(t *testing.T) {
			dict := templateDict(tc.values...)
			require.Equal(t, tc.expected, dict)
		})
	}
}

func TestBadgeColor(t *testing.T) {
	tests := []struct {
		status   string
		expected enum.TaskStatusColor
		err      error
	}{
		{
			status:   "",
			expected: enum.TaskStatusColorSecondary,
		},
		{
			status:   "created",
			expected: enum.TaskStatusColorInfo,
		},
		{
			status:   "running",
			expected: enum.TaskStatusColorPrimary,
		},
		{
			status:   "completed",
			expected: enum.TaskStatusColorSuccess,
		},
		{
			status:   "failed",
			expected: enum.TaskStatusColorDanger,
		},
		{
			status:   "cancelled",
			expected: enum.TaskStatusColorSecondary,
		},
		{
			status:   "invalid",
			expected: enum.TaskStatusColorSecondary,
			err:      fmt.Errorf("invalid task status: %q", "invalid"),
		},
	}
	for i, tc := range tests {
		t.Run(fmt.Sprintf("Test Case %d", i), func(t *testing.T) {
			color, err := enum.BadgeColor(tc.status)
			if tc.err != nil {
				require.Error(t, err)
				require.Equal(t, tc.err.Error(), err.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, color)
			}
		})
	}
}

func TestExperimentBadgeColor(t *testing.T) {
	// TODO: Add tests for experiment status badge color
	// Secondary color is returned for invalid or unknown statuses
	// Primary color is returned for ready status
	// Success color is returned for active status
	// Danger color is returned for archived status
	// Info color is returned for draft status
}

func TestTaskTypeIcon(t *testing.T) {
	tests := []struct {
		taskType string
		expected enum.TaskIcon
		err      error
	}{
		{
			taskType: enum.TaskUnknown.String(),
			expected: enum.TaskIconUnknown,
		},
		{
			taskType: enum.TaskCustom.String(),
			expected: enum.TaskIconCustom,
		},
		{
			taskType: enum.TaskClassification.String(),
			expected: enum.TaskIconClassification,
		},
		{
			taskType: enum.TaskGeneration.String(),
			expected: enum.TaskIconGeneration,
		},
		{
			taskType: enum.TaskQuestionAnswering.String(),
			expected: enum.TaskIconQuestionAnswering,
		},
		{
			taskType: enum.TaskSummarization.String(),
			expected: enum.TaskIconSummarization,
		},
		{
			taskType: enum.TaskTranslation.String(),
			expected: enum.TaskIconTranslation,
		},
		{
			taskType: "invalid",
			expected: enum.TaskIconUnknown,
			err:      fmt.Errorf("invalid task type: %q", "invalid"),
		},
		{
			taskType: "",
			expected: enum.TaskIconUnknown,
		},
	}
	for i, tc := range tests {
		t.Run(fmt.Sprintf("Test Case %d", i), func(t *testing.T) {
			icon, err := enum.TaskTypeIcon(tc.taskType)
			if tc.err != nil {
				require.Error(t, err)
				require.Equal(t, tc.err.Error(), err.Error())
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.expected, icon)
			}
		})
	}
}
