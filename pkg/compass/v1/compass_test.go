package compass_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	compass "go.rtnl.ai/endeavor/pkg/compass/v1"
)

func TestGenerateTestCasesResponse_JSONPane(t *testing.T) {
	t.Run("pane as quoted string", func(t *testing.T) {
		const payload = `{"test_cases":[{"name":"TC","testCase":"{\"context\":\"x\"}"}],"pane":"2"}`
		var r compass.GenerateTestCasesResponse
		require.NoError(t, json.Unmarshal([]byte(payload), &r))
		require.Equal(t, 2, int(r.Pane))
		require.NoError(t, r.Validate())
	})
	t.Run("pane as number", func(t *testing.T) {
		const payload = `{"test_cases":[{"name":"TC","testCase":"body"}],"pane":1}`
		var r compass.GenerateTestCasesResponse
		require.NoError(t, json.Unmarshal([]byte(payload), &r))
		require.Equal(t, 1, int(r.Pane))
		require.NoError(t, r.Validate())
	})
}

func TestGenerateTestCasesResponse(t *testing.T) {
	t.Run("nil receiver", func(t *testing.T) {
		var r *compass.GenerateTestCasesResponse
		err := r.Validate()
		require.Error(t, err)
		require.Contains(t, err.Error(), "nil")
	})

	t.Run("no test cases", func(t *testing.T) {
		r := &compass.GenerateTestCasesResponse{TestCases: nil}
		err := r.Validate()
		require.Error(t, err)
		require.Contains(t, err.Error(), "test_cases must not be empty")
	})

	t.Run("empty name", func(t *testing.T) {
		r := &compass.GenerateTestCasesResponse{
			TestCases: []compass.TestCase{{Name: " ", TestCase: "A test case."}},
		}
		err := r.Validate()
		require.Error(t, err)
		require.Contains(t, err.Error(), "name")
	})

	t.Run("empty test case", func(t *testing.T) {
		r := &compass.GenerateTestCasesResponse{
			TestCases: []compass.TestCase{{Name: "Test Case 1", TestCase: " "}},
		}
		err := r.Validate()
		require.Error(t, err)
		require.Contains(t, err.Error(), "testCase is required")
	})

	t.Run("valid", func(t *testing.T) {
		r := &compass.GenerateTestCasesResponse{
			TestCases: []compass.TestCase{
				{Name: "Test Case 1", TestCase: "A test case."},
				{Name: "Test Case 2", TestCase: "Another test case."},
			},
		}
		require.NoError(t, r.Validate())
	})

	t.Run("many test cases allowed", func(t *testing.T) {
		cases := make([]compass.TestCase, 5)
		for i := range cases {
			cases[i] = compass.TestCase{Name: strings.Repeat("a", i+1), TestCase: "body"}
		}
		r := &compass.GenerateTestCasesResponse{TestCases: cases}
		require.NoError(t, r.Validate())
	})
}
