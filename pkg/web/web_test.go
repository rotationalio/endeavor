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

// TODO: Add tests for truncate function.
func TestTruncate(t *testing.T) {
	// Add test for an empty string.
	// Add test for a string that is shorter than the length.
	// Add test for a string that is longer than the length.
	// Add test for a string that is equal to the length.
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
		status   enum.TaskStatus
		expected string
		err      error
	}{
		{
			status:   enum.TaskStatusUnknown,
			expected: "muted",
		},
		{
			status:   enum.TaskStatusCreated,
			expected: "info",
		},
		{
			status:   enum.TaskStatusRunning,
			expected: "primary",
		},
		{
			status:   enum.TaskStatusCompleted,
			expected: "success",
		},
		{
			status:   enum.TaskStatusFailed,
			expected: "danger",
		},
		{
			status:   enum.TaskStatusCanceled,
			expected: "secondary",
		},
	}
	for i, tc := range tests {
		require.Equal(t, tc.expected, tc.status.BadgeColor(), "unexpected badge color for test case %d", i)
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

func TestAdd(t *testing.T) {
	tests := []struct {
		a        int
		b        int
		expected int
	}{
		{a: 1, b: 2, expected: 3},
		{a: 0, b: 0, expected: 0},
		{a: -1, b: 1, expected: 0},
		{a: 1, b: -1, expected: 0},
		{a: 0, b: -1, expected: -1},
		{a: -1, b: 0, expected: -1},
	}
	for i, tc := range tests {
		require.Equal(t, tc.expected, add(tc.a, tc.b), "unexpected add result for test case %d", i)
	}
}

func TestCompact(t *testing.T) {
	tests := []struct {
		n        int64
		expected string
	}{
		{n: 0, expected: "0"},
		{n: 477, expected: "477"},
		{n: 1000, expected: "1K"},
		{n: 2498, expected: "2.5K"},
		{n: 1000000, expected: "1M"},
		{n: 2450000, expected: "2.5M"},
		{n: 1000000000, expected: "1B"},
		{n: 2450000000, expected: "2.5B"},
	}
	for i, tc := range tests {
		require.Equal(t, tc.expected, compact(tc.n), "unexpected compact amount for the initial value %d", i)
	}
}

func TestJoin(t *testing.T) {
	tests := []struct {
		values    []string
		separator string
		expected  string
	}{
		{values: []string{}, separator: ",", expected: ""},
		{values: []string{"apple"}, separator: ", ", expected: "apple"},
		{values: []string{"apple", "banana", "cherry"}, separator: ", ", expected: "apple, banana, cherry"},
		{values: []string{"apple", "banana", "cherry"}, separator: "-", expected: "apple-banana-cherry"},
	}
	for i, tc := range tests {
		require.Equal(t, tc.expected, join(tc.values, tc.separator), "unexpected result for test case %d", i)
	}
}

func TestCommalist(t *testing.T) {
	tests := []struct {
		values   []string
		expected string
	}{
		{values: []string{}, expected: ""},
		{values: []string{"apple"}, expected: "apple"},
		{values: []string{"apple", "banana", "cherry"}, expected: "apple, banana, cherry"},
	}
	for i, tc := range tests {
		require.Equal(t, tc.expected, commalist(tc.values), "unexpected result for test case %d", i)
	}
}
