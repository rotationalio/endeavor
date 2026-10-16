package errors_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/validation"
)

// TestValidationErrorNilFields checks that nil field errors are ignored and real
// field errors are kept.
func TestValidationErrorNilFields(t *testing.T) {
	var absent *validation.FieldError
	require.NoError(t, errors.ValidationError(nil, absent))

	missing := validation.Missing("name")
	err := errors.ValidationError(nil, absent, missing, absent)
	var got validation.Errors
	require.ErrorAs(t, err, &got)
	require.Equal(t, validation.Errors{missing}, got)
}
