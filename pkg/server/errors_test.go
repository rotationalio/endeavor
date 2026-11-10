package server

import (
	"errors"
	"testing"

	pkgerrors "go.rtnl.ai/endeavor/pkg/errors"
)

func Test_CleanTemplateErrorText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   string
		want string
	}{
		{"template: :4: unexpected EOF", "Unexpected EOF"},
		{"template: foo:12: function \"bar\" not defined", `Function "bar" not defined`},
		{"unexpected EOF", "Unexpected EOF"},
		{"Already Capitalized", "Already Capitalized"},
		{"", ""},
	}

	for _, tc := range tests {
		if got := cleanTemplateErrorText(tc.in); got != tc.want {
			t.Errorf("cleanTemplateErrorText(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func Test_PromptRenderUserMessage(t *testing.T) {
	t.Parallel()

	joined := errors.Join(pkgerrors.ErrPromptRender, errors.New("template: :4: unexpected EOF"))
	want := "Prompt error: Unexpected EOF"
	if got := promptRenderUserMessage(joined); got != want {
		t.Errorf("promptRenderUserMessage() = %q, want %q", got, want)
	}

	if got := promptRenderUserMessage(pkgerrors.ErrPromptRender); got != "Prompt error:" {
		t.Errorf("promptRenderUserMessage(sentinel) = %q", got)
	}
}
