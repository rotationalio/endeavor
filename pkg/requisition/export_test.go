package requisition

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/ulid"
)

func TestImportTestCaseVersion(t *testing.T) {
	for _, tc := range []struct {
		name        string
		input, want int
	}{
		{"default to version one", 0, 1},
		{"preserve exported version", 4, 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			version, err := importTestCaseVersion(ulid.Make(), TestCaseComplete{Version: tc.input})
			require.NoError(t, err, "the exported test case should import successfully")
			require.Equal(t, tc.want, version.Version, "only a missing or zero version should use the default")
		})
	}
}
