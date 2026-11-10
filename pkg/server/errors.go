package server

import (
	"net/http"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/x/validation"
)

// TODO: these should be moved to the errors package and not be hardcoded here.
var (
	ErrMissingID   = errors.New("resource id required for this operation")
	ErrIDMismatch  = errors.New("resource id does not match request id")
	ErrNotFound    = errors.New("resource not found")
	ErrNotAllowed  = errors.New("method not allowed")
	ErrNoTestCases = errors.New("no test cases found for this task")
	ErrNotAccepted = errors.New("the accepted formats are not offered by the server")
	ErrAPIOnly     = errors.New("this is an API-only endpoint, htmx requests are not supported")
	ErrHTMXOnly    = errors.New("this is a front-end support endpoint, API requests are not supported")
)

// Render the not found error page
func (s *Server) NotFound(c *gin.Context) {
	c.Negotiate(http.StatusNotFound, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		HTMLName: "errors/status/404.html",
		HTMLData: scene.New(c).Error(ErrNotFound),
		JSONData: api.NotFound,
	})
}

// Render the not allowed error page
func (s *Server) NotAllowed(c *gin.Context) {
	c.Negotiate(http.StatusMethodNotAllowed, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		HTMLName: "errors/status/405.html",
		HTMLData: scene.New(c).Error(ErrNotAllowed),
		JSONData: api.NotAllowed,
	})
}

// Render the internal server error page
func (s *Server) InternalError(c *gin.Context) {
	c.Negotiate(http.StatusInternalServerError, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		HTMLName: "errors/status/500.html",
		HTMLData: scene.New(c).Error(nil),
		JSONData: api.InternalError,
	})
}

// operationError maps errors to the appropriate HTTP status error to distinguish
// between 4XX and 5XX errors.
func (s *Server) operationError(err error, message string) *errors.HTTPError {
	var (
		validationErrors validation.Errors
		modalityMismatch errors.ModalityMismatchError
		notReady         errors.ExperimentNotReady
	)
	switch {
	case errors.As(err, &validationErrors):
		return api.Error(http.StatusUnprocessableEntity, err, message)
	case errors.As(err, &modalityMismatch):
		return api.Error(http.StatusUnprocessableEntity, modalityMismatch, "")
	case errors.Is(err, errors.ErrPromptRender), errors.Is(err, errors.ErrInvalidModel):
		return experimentPreflightError(err)
	case errors.As(err, &notReady):
		return experimentPreflightError(err)
	default:
		return s.ReplyStoreError(err, resource.Agent)
	}
}

// experimentPreflightError maps gyro preflight failures to stable client-facing
// messages and error_code values.
func experimentPreflightError(err error) *errors.HTTPError {
	switch {
	case errors.Is(err, errors.ErrPromptRender):
		return api.ErrorWithCode(
			http.StatusUnprocessableEntity,
			err,
			promptRenderUserMessage(err),
			api.ErrorCodePromptRender,
		)
	case errors.Is(err, errors.ErrInvalidModel):
		return api.ErrorWithCode(
			http.StatusUnprocessableEntity,
			err,
			err.Error(),
			api.ErrorCodeInvalidModel,
		)
	}

	var notReady errors.ExperimentNotReady
	if errors.As(err, &notReady) {
		return api.ErrorWithCode(
			http.StatusUnprocessableEntity,
			err,
			err.Error(),
			api.ErrorCodeExperimentNotReady,
		)
	}

	return api.Error(http.StatusInternalServerError, err, "could not run experiment")
}

// promptRenderUserMessage builds the Run/preflight prompt error shown to users.
func promptRenderUserMessage(err error) string {
	const base = "Prompt error:"
	if detail := cleanPromptRenderDetail(err); detail != "" {
		return base + " " + detail
	}
	return base
}

// cleanPromptRenderDetail extracts the template-engine cause from a joined
// preflight error and strips the "template: name:line:" prefix.
func cleanPromptRenderDetail(err error) string {
	if err == nil {
		return ""
	}

	// errors.Join implements Unwrap() []error; there is no stdlib helper to list causes.
	type joinedErrors interface{ Unwrap() []error }
	if joined, ok := err.(joinedErrors); ok {
		for _, cause := range joined.Unwrap() {
			if cause == nil || cause.Error() == errors.ErrPromptRender.Error() {
				continue
			}
			return cleanTemplateErrorText(cause.Error())
		}
	}

	detail := cleanTemplateErrorText(err.Error())
	if detail == "" || strings.EqualFold(detail, errors.ErrPromptRender.Error()) {
		return ""
	}
	return detail
}

// Matches Go text/template errors like "template: :4: unexpected EOF" or
// "template: name:12: function "foo" not defined".
var templateErrorPrefix = regexp.MustCompile(`(?i)^template:\s*[^:]*:\d+:\s*`)

// cleanTemplateErrorText turns "template: :4: unexpected EOF" into "Unexpected EOF".
func cleanTemplateErrorText(msg string) string {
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
