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
			NestedJSON([]byte("null")),
			require.True,
		},
		{
			"EmptyObject",
			NestedJSON([]byte("{}")),
			require.True,
		},
		{
			"EmptyArray",
			NestedJSON([]byte("[]")),
			require.True,
		},
		{
			"EmptyString",
			NestedJSON([]byte("")),
			require.True,
		},
		{
			"NonEmptyJSON",
			NestedJSON([]byte(`{"foo":"bar"}`)),
			require.False,
		},
		{
			"InvalidJSON",
			NestedJSON([]byte(`{foo": "bar"`)),
			require.False,
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.assert(t, tc.input.IsZero(), "test case %d failed", i)
		})
	}
}
