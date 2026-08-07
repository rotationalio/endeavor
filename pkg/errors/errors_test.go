package errors_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.rtnl.ai/endeavor/pkg/errors"
)

func TestExperimentNotReady(t *testing.T) {
	t.Run("CheckErrorType", func(t *testing.T) {
		tests := []error{
			errors.ErrMissingModel,
			errors.ErrMissingContextType,
			errors.ErrMissingInputModality,
			errors.ErrMissingOutputModality,
			errors.ErrModalityMismatch,
			errors.ErrMissingRenderer,
			errors.ErrMissingPrompts,
			errors.ErrNoTestCases,
			errors.ErrNotRunnableState,
			errors.ErrImmutableExperiment,
		}

		for i, err := range tests {
			var notReady errors.ExperimentNotReady
			ok := errors.As(err, &notReady)
			assert.True(t, ok, "expected error to be of type ExperimentNotReady in test %d", i)
		}
	})

	t.Run("NoStrings", func(t *testing.T) {
		tests := []error{
			errors.ErrDSNParse,
			errors.ErrMissingDSN,
			errors.ErrMissingHostOrPath,
			errors.ErrMissingScheme,
			errors.ErrNoDatabase,
			errors.ErrPathRequired,
			errors.ErrUnhandledURI,
			errors.ErrUnknownScheme,
			errors.New("this is a random test error"),
			errors.Join(errors.ErrDSNParse, errors.ErrMissingDSN),
		}

		for i, err := range tests {
			var notReady errors.ExperimentNotReady
			ok := errors.As(err, &notReady)
			assert.False(t, ok, "expected error to not be of type ExperimentNotReady in test %d", i)
			assert.Empty(t, notReady, "expected notReady to be nil in test %d", i)
		}
	})
}
