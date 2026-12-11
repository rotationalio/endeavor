package web

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/horizon/provider"
)

// Verifies Horizon provider statuses retain Endeavor's UI colors, icons, and labels.
func TestProviderStatusPresentation(t *testing.T) {
	tests := []struct {
		status provider.Status
		want   providerStatusDisplay
	}{
		{status: provider.StatusUnknown, want: providerStatusDisplay{BadgeColor: "badge rounded-pill badge-subtle-secondary", Icon: "far fa-fw fa-question-circle", Label: "Unknown Status"}},
		{status: provider.StatusPending, want: providerStatusDisplay{BadgeColor: "badge rounded-pill badge-subtle-info", Icon: "fas fa-fw fa-hourglass-start", Label: "Pending"}},
		{status: provider.StatusDisabled, want: providerStatusDisplay{BadgeColor: "badge rounded-pill badge-subtle-secondary", Icon: "fas fa-fw fa-ban", Label: "Disabled"}},
		{status: provider.StatusDisconnected, want: providerStatusDisplay{BadgeColor: "badge rounded-pill badge-subtle-secondary", Icon: "fas fa-fw fa-plug", Label: "Disconnected"}},
		{status: provider.StatusInitializing, want: providerStatusDisplay{BadgeColor: "badge rounded-pill badge-subtle-warning", Icon: "fas fa-fw fa-spinner", Label: "Initializing"}},
		{status: provider.StatusConnected, want: providerStatusDisplay{BadgeColor: "badge rounded-pill badge-subtle-success", Icon: "far fa-fw fa-check-circle", Label: "Connected"}},
		{status: provider.StatusError, want: providerStatusDisplay{BadgeColor: "badge rounded-pill badge-subtle-danger", Icon: "far fa-fw fa-circle-xmark", Label: "Error Connecting"}},
		{status: provider.StatusAuthRequired, want: providerStatusDisplay{BadgeColor: "badge rounded-pill badge-subtle-warning", Icon: "fas fa-fw fa-key", Label: "Sign-In Required"}},
		{status: provider.StatusRegRequired, want: providerStatusDisplay{BadgeColor: "badge rounded-pill badge-subtle-warning", Icon: "far fa-fw fa-id-card", Label: "Application Registration Required"}},
		{status: provider.Status(255), want: providerStatusDisplay{BadgeColor: "badge rounded-pill badge-subtle-secondary", Icon: "far fa-fw fa-question-circle", Label: "Unknown Status"}},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("status-%d", test.status), func(t *testing.T) {
			require.Equal(t, test.want, providerStatusView(test.status))
		})
	}
}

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

func TestFormatFileSize(t *testing.T) {
	zero := int64(0)
	kib := int64(1024)
	miB := int64(1024 * 1024)
	maxInt64 := int64(^uint64(0) >> 1)
	nilSize := (*int64)(nil)

	tests := []struct {
		name     string
		size     *int64
		expected string
	}{
		{name: "nil", size: nilSize, expected: ""},
		{name: "bytes", size: &zero, expected: "0 B"},
		{name: "kilobytes", size: &kib, expected: "1.0 KB"},
		{name: "megabytes", size: &miB, expected: "1.0 MB"},
		{name: "exabytes", size: &maxInt64, expected: "8.0 EB"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, formatFileSize(tc.size))
		})
	}
}

func TestFormatLatency(t *testing.T) {
	tests := []struct {
		name     string
		ms       float64
		expected string
	}{
		{name: "negative", ms: -5, expected: "<1ms"},
		{name: "zero", ms: 0, expected: "<1ms"},
		{name: "just under 1ms", ms: 0.996, expected: "<1ms"},
		{name: "exact 1ms", ms: 1, expected: "1ms"},
		{name: "milliseconds", ms: 450, expected: "450ms"},
		{name: "just under rounding threshold", ms: 999.4, expected: "999ms"},
		{name: "rounds to 1s", ms: 999.5, expected: "1.00s"},
		{name: "exact 1s", ms: 1000, expected: "1.00s"},
		{name: "multi-second", ms: 8002.31, expected: "8.00s"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.expected, formatLatency(tc.ms))
		})
	}
}

func TestCompact(t *testing.T) {
	intVal := 2498
	int32Val := int32(1000)
	int64Val := int64(2450000)

	tests := []struct {
		n         any
		precision []int
		expected  string
	}{
		{n: 0, expected: "0"},
		{n: 477, expected: "477"},
		{n: 1000, expected: "1K"},
		{n: 2498, expected: "2.5K"},
		{n: 1000000, expected: "1M"},
		{n: 2450000, expected: "2.5M"},
		{n: 1000000000, expected: "1B"},
		{n: int64(2450000000), expected: "2.5B"},
		{n: &intVal, expected: "2.5K"},
		{n: int32Val, expected: "1K"},
		{n: &int32Val, expected: "1K"},
		{n: int64Val, expected: "2.5M"},
		{n: &int64Val, expected: "2.5M"},
		{n: (*int)(nil), expected: ""},
		{n: (*int32)(nil), expected: ""},
		{n: (*int64)(nil), expected: ""},
		{n: 131072, precision: []int{0}, expected: "131K"},
		{n: 2498, precision: []int{0}, expected: "2K"},
		{n: 2500, precision: []int{0}, expected: "3K"},
	}
	for i, tc := range tests {
		require.Equal(t, tc.expected, compact(tc.n, tc.precision...), "unexpected compact amount for the initial value %d", i)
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

func TestCompassOutputMime(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{input: "", expected: "unknown/unknown"},
		{input: "text/plain", expected: "text/plain"},
		{input: "application/json", expected: "application/json"},
		{input: "text/markdown", expected: "text/markdown"},
		{input: "text", expected: "text/plain"},
		{input: "plain", expected: "text/plain"},
		{input: "json", expected: "application/json"},
		{input: "markdown", expected: "text/markdown"},
		{input: "unknown", expected: "unknown/unknown"},
	}

	for i, tc := range tests {
		require.Equal(t, tc.expected, compassOutputMime(tc.input), "unexpected result for test case %d", i)
	}
}

func TestCompassNormalizeScoring(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{input: "", expected: ""},
		{input: "3-point-likert", expected: "3-point-likert"},
		{input: "5-point-likert", expected: "5-point-likert"},
		{input: "boolean", expected: "boolean"},
		{input: "numeric", expected: "numeric"},
		{input: "3_point_likert", expected: "3-point-likert"},
		{input: "5_point_likert", expected: "5-point-likert"},
		{input: "boolean_", expected: "boolean"},
		{input: "numeric_", expected: "numeric"},
		{input: "  BOOLEAN  ", expected: "boolean"},
		{input: "bool ean", expected: "boolean"},
		{input: "NUMERIC", expected: "numeric"},
		{input: "3 point likert", expected: "3-point-likert"},
		{input: "5  point  likert", expected: "5-point-likert"},
		{input: "3_point likert", expected: "3-point-likert"},
		{input: "5_point likert", expected: "5-point-likert"},
		{input: "categorical", expected: "categorical"},
		{input: "cat egorical", expected: "categorical"},
	}

	for i, tc := range tests {
		require.Equal(t, tc.expected, compassNormalizeScoring(tc.input), "unexpected result for test case %d", i)
	}
}

func TestHasCost(t *testing.T) {
	var (
		zero    float64 = 0
		perTok  float64 = 0.00003
		nilCost *float64
	)

	require.False(t, hasCost(nil))
	require.False(t, hasCost(nilCost))
	require.True(t, hasCost(&zero))
	require.True(t, hasCost(&perTok))
}

func TestFormatCostPerMillion(t *testing.T) {
	var (
		zero         float64 = 0
		perTok       float64 = 0.00003
		freeSentinel float64 = -1
		nilCost      *float64
		f32          float32 = 0.000001
		nilF32       *float32
	)

	tests := []struct {
		input    any
		expected string
	}{
		// Per-token USD costs are scaled to per-1M and formatted with 2 decimals.
		// Templates add the "$" prefix; this helper returns the numeric portion only.
		{input: float64(0), expected: "0.00"},
		{input: 0.000001, expected: "1.00"},
		{input: 0.00003, expected: "30.00"},
		{input: 0.0000007, expected: "0.70"},
		{input: &zero, expected: "0.00"},
		{input: &perTok, expected: "30.00"},
		{input: f32, expected: "1.00"},
		{input: &f32, expected: "1.00"},
		{input: nilCost, expected: ""},
		{input: nilF32, expected: ""},
		{input: float64(-1), expected: "0.00"},
		{input: &freeSentinel, expected: "0.00"},
		{input: 1000, expected: "1000"}, // non-float types are passed through
	}
	for i, tc := range tests {
		require.Equal(t, tc.expected, formatCostPerMillion(tc.input), "unexpected result for test case %d", i)
	}
}
