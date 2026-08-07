package server_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/server"
)

// TestExperimentSchedulingTransition verifies only the initial Draft-to-Ready
// transition schedules experiment work; later edits cannot enqueue duplicate runs.
func TestExperimentSchedulingTransition(t *testing.T) {
	tests := []struct {
		name     string
		previous enum.ExperimentStatus
		current  enum.ExperimentStatus
		expected bool
	}{
		{
			name:     "draft becomes ready",
			previous: enum.ExperimentStatusDraft,
			current:  enum.ExperimentStatusReady,
			expected: true,
		},
		{
			name:     "already ready",
			previous: enum.ExperimentStatusReady,
			current:  enum.ExperimentStatusReady,
			expected: false,
		},
		{
			name:     "draft remains draft",
			previous: enum.ExperimentStatusDraft,
			current:  enum.ExperimentStatusDraft,
			expected: false,
		},
		{
			name:     "active edit",
			previous: enum.ExperimentStatusActive,
			current:  enum.ExperimentStatusActive,
			expected: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := server.ShouldScheduleExperimentForTest(test.previous, test.current)
			require.Equal(t, test.expected, actual)
		})
	}
}
