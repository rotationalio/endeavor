package errors_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	pkgerrors "go.rtnl.ai/endeavor/pkg/errors"
)

func TestPromptRenderError(t *testing.T) {
	t.Parallel()

	t.Run("ErrorWithCause", func(t *testing.T) {
		err := pkgerrors.NewPromptRenderError(errors.New("template: :4: unexpected EOF"))
		assert.Equal(t, "Prompt error: Unexpected EOF", err.Error())
		require.ErrorIs(t, err, pkgerrors.ErrPromptRender)

		var notReady pkgerrors.ExperimentNotReady
		assert.True(t, pkgerrors.As(err, &notReady))
	})

	t.Run("ErrorWithoutCause", func(t *testing.T) {
		err := pkgerrors.NewPromptRenderError(nil)
		assert.Equal(t, "Prompt error:", err.Error())
		require.ErrorIs(t, err, pkgerrors.ErrPromptRender)
	})

	t.Run("CleanTemplatePrefix", func(t *testing.T) {
		tests := []struct {
			in   string
			want string
		}{
			{"template: :4: unexpected EOF", "Prompt error: Unexpected EOF"},
			{"template: foo:12: function \"bar\" not defined", `Prompt error: Function "bar" not defined`},
			{"unexpected EOF", "Prompt error: Unexpected EOF"},
			{"Already Capitalized", "Prompt error: Already Capitalized"},
			{"", "Prompt error:"},
		}

		for _, tc := range tests {
			var cause error
			if tc.in != "" {
				cause = errors.New(tc.in)
			}
			got := pkgerrors.NewPromptRenderError(cause).Error()
			assert.Equal(t, tc.want, got, "cause %q", tc.in)
		}
	})
}
