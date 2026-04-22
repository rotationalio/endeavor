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

	t.Run("empty test_cases", func(t *testing.T) {
		r := &compass.GenerateTestCasesResponse{TestCases: nil}
		err := r.Validate()
		require.Error(t, err)
		require.Contains(t, err.Error(), "empty")
	})

	t.Run("empty name", func(t *testing.T) {
		r := &compass.GenerateTestCasesResponse{
			TestCases: []compass.TestCase{{Name: " ", TestCase: "body"}},
		}
		err := r.Validate()
		require.Error(t, err)
		require.Contains(t, err.Error(), "name")
	})

	t.Run("empty testCase", func(t *testing.T) {
		r := &compass.GenerateTestCasesResponse{
			TestCases: []compass.TestCase{{Name: "n", TestCase: "\t"}},
		}
		err := r.Validate()
		require.Error(t, err)
		require.Contains(t, err.Error(), "testCase")
	})

	t.Run("valid", func(t *testing.T) {
		r := &compass.GenerateTestCasesResponse{
			TestCases: []compass.TestCase{
				{Name: "a", TestCase: "x"},
				{Name: "b", TestCase: "y"},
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
