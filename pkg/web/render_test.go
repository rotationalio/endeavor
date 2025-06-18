package web

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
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

func TestMetricType(t *testing.T) {
	tests := []struct {
		mt       string
		expected MetricIcon
		err      error
	}{
		{
			mt:       "boolean",
			expected: MetricIconBoolean,
		},
		{
			mt:       "3-point-likert",
			expected: MetricIconThreePointLikert,
		},
		{
			mt:       "5-point-likert",
			expected: MetricIconFivePointLikert,
		},
		{
			mt:       "numeric",
			expected: MetricIconNumeric,
		},
		{
			mt:       "free-text",
			expected: MetricIconFreeText,
		},
		{
			mt:       "",
			expected: MetricIconUnknown,
		},
		{
			mt:       "invalid",
			expected: MetricIconUnknown,
			err:      fmt.Errorf("invalid metric type: %q", "invalid"),
		},
	}
	for i, tc := range tests {
		t.Run(fmt.Sprintf("Test Case %d", i), func(t *testing.T) {
			icon, err := metrictype(tc.mt)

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
