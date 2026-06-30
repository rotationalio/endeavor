package api_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/api/v2"
)

func TestNestedJSONIsZero(t *testing.T) {
	tests := []struct {
		name   string
		input  NestedJSON
		assert require.BoolAssertionFunc
	}{
		{
			"Nil",
			nil,
			require.True,
		},
		{
			"Empty",
			NestedJSON{},
			require.True,
		},
		{
			"Null",
			NestedJSON{0: 0},
			require.True,
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.assert(t, tc.input.IsZero(), "test case %d failed", i)
		})
	}
}
