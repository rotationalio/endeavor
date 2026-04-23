package compass_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	compass "go.rtnl.ai/endeavor/pkg/compass/v1"
)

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
