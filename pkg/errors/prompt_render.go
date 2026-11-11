package errors

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// PromptRenderError describes a prompt template failure while retaining
// ErrPromptRender for classification by callers.
type PromptRenderError string

func (e PromptRenderError) Error() string {
	return string(e)
}

func (e PromptRenderError) Unwrap() error {
	return ErrPromptRender
}

// NewPromptRenderError builds a PromptRenderError with a cleaned user message.
func NewPromptRenderError(cause error) PromptRenderError {
	const base = "Prompt error:"
	if cause == nil {
		return PromptRenderError(base)
	}
	if detail := CleanTemplateErrorText(cause.Error()); detail != "" {
		return PromptRenderError(base + " " + detail)
	}
	return PromptRenderError(base)
}

// Matches Go text/template errors like "template: :4: unexpected EOF" or
// "template: name:12: function "foo" not defined".
var templateErrorPrefix = regexp.MustCompile(`(?i)^template:\s*[^:]*:\d+:\s*`)

// CleanTemplateErrorText turns "template: :4: unexpected EOF" into "Unexpected EOF".
func CleanTemplateErrorText(msg string) string {
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return ""
	}

	msg = templateErrorPrefix.ReplaceAllString(msg, "")
	msg = strings.TrimSpace(msg)
	if msg == "" {
		return ""
	}

	r, size := utf8.DecodeRuneInString(msg)
	if unicode.IsLower(r) {
		msg = string(unicode.ToUpper(r)) + msg[size:]
	}
	return msg
}
