package errtest

import (
	"testing"

	"github.com/stretchr/testify/require"
	apperrors "go.rtnl.ai/endeavor/pkg/errors"
)

// RequireValidationFields asserts err is a ValidationErrors value containing
// exactly the specified field keys.
func RequireValidationFields(t *testing.T, err error, fields ...string) {
	t.Helper()

	require.Error(t, err)
	var verr apperrors.ValidationErrors
	require.ErrorAs(t, err, &verr)
	require.Len(t, verr, len(fields))

	got := verr.Map()
	for _, field := range fields {
		require.Contains(t, got, field)
	}
}
