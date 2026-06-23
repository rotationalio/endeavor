package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

//=============================================================================
// Error Replies
//=============================================================================

var (
	Unsuccessful  = Reply{Success: false}
	NotFound      = Reply{Success: false, Error: "resource not found"}
	NotAllowed    = Reply{Success: false, Error: "method not allowed"}
	InternalError = Reply{Success: false, Error: "an internal error occurred"}
)

// Error constructs a new reply for an error value.
func Error(err any) Reply {
	if err == nil {
		return Unsuccessful
	}

	rep := Reply{Success: false}
	switch err := err.(type) {
	case ValidationErrors:
		rep = validationReply(err)
	case error:
		rep.Error = err.Error()
	case string:
		rep.Error = err
	case fmt.Stringer:
		rep.Error = err.String()
	case json.Marshaler:
		data, e := err.MarshalJSON()
		if e != nil {
			panic(err)
		}
		rep.Error = string(data)
	default:
		rep.Error = "unhandled error response"
	}

	return rep
}

//=============================================================================
// HTTP Status Errors
//=============================================================================

// StatusError decodes an APIv2 error response.
type StatusError struct {
	StatusCode int
	Reply      Reply
}

// Error returns a string representation of the status error.
func (e *StatusError) Error() string {
	return fmt.Sprintf("[%d] %s", e.StatusCode, e.Reply.Error)
}

// ErrorStatus returns the HTTP status code from an error.
func ErrorStatus(err error) int {
	if err == nil {
		return http.StatusOK
	}

	if e, ok := err.(*StatusError); ok && isHTTPStatusCode(e.StatusCode) {
		return e.StatusCode
	}

	return http.StatusInternalServerError
}

//=============================================================================
// Error Detail
//=============================================================================

// ErrorDetail is a list of per-field validation errors.
type ErrorDetail []*DetailError

// DetailError describes a specific invalid field in a request payload.
type DetailError struct {
	Field string `json:"field"`
	Error string `json:"error"`
}

//=============================================================================
// Field Error Type
//=============================================================================

// FieldError represents a single validation issue for one field.
type FieldError struct {
	verb  string
	field string
	issue string
}

// Error returns the rendered field error string.
func (e *FieldError) Error() string {
	return fmt.Sprintf("%s %s: %s", e.verb, e.field, e.issue)
}

// Subfield prefixes the current field name with a parent field.
func (e *FieldError) Subfield(parent string) *FieldError {
	e.field = fmt.Sprintf("%s.%s", parent, e.field)
	return e
}

// SubfieldArray prefixes the field name with a parent array element path.
func (e *FieldError) SubfieldArray(parent string, index int) *FieldError {
	e.field = fmt.Sprintf("%s[%d].%s", parent, index, e.field)
	return e
}

//=============================================================================
// Field Error Constructors
//=============================================================================

// MissingField returns a field error indicating a required field is absent.
func MissingField(field string) *FieldError {
	return &FieldError{verb: "missing", field: field, issue: "this field is required"}
}

// IncorrectField returns a field error indicating the value is invalid.
func IncorrectField(field, issue string) *FieldError {
	return &FieldError{verb: "invalid field", field: field, issue: issue}
}

// IncorrectFieldAtIndex returns a field error for an indexed collection element.
func IncorrectFieldAtIndex(field string, index int, issue string) *FieldError {
	return &FieldError{verb: "invalid field", field: fmt.Sprintf("%s[%d]", field, index), issue: issue}
}

// ReadOnlyField returns a field error indicating the field cannot be user-written.
func ReadOnlyField(field string) *FieldError {
	return &FieldError{verb: "read-only field", field: field, issue: "this field cannot be written by the user"}
}

// DuplicateField returns a field error for values that must be unique.
func DuplicateField(field, value string) *FieldError {
	return &FieldError{verb: "duplicate field", field: field, issue: fmt.Sprintf("the value '%s' is already present for this field", value)}
}

// OneOfMissing returns a field error indicating one of the fields is required.
func OneOfMissing(fields ...string) *FieldError {
	var fieldstr string
	switch len(fields) {
	case 0:
		panic("no fields specified for one of")
	case 1:
		return MissingField(fields[0])
	default:
		fieldstr = fieldList(fields...)
	}

	return &FieldError{verb: "missing one of", field: fieldstr, issue: "at most one of these fields is required"}
}

// OneOfTooMany returns a field error indicating only one field can be set.
func OneOfTooMany(fields ...string) *FieldError {
	if len(fields) < 2 {
		panic("must specify at least two fields for one of too many")
	}

	return &FieldError{verb: "specify only one of", field: fieldList(fields...), issue: "at most one of these fields may be specified"}
}

//=============================================================================
// Validation Error Aggregates
//=============================================================================

// ValidationErrors aggregates field-level validation issues.
type ValidationErrors []*FieldError

// ValidationError appends field validation errors into a single error chain.
func ValidationError(err error, errs ...*FieldError) error {
	var verr ValidationErrors
	if err == nil {
		verr = make(ValidationErrors, 0, len(errs))
	} else {
		var ok bool
		if verr, ok = err.(ValidationErrors); !ok {
			verr = make(ValidationErrors, 0, len(errs)+1)
			verr = append(verr, &FieldError{verb: "invalid", field: "input", issue: err.Error()})
		}
	}

	for _, e := range errs {
		if e != nil {
			verr = append(verr, e)
		}
	}

	if len(verr) == 0 {
		return nil
	}

	return verr
}

// Prefix prepends a path segment to every validation field name.
func (e ValidationErrors) Prefix(prefix string) ValidationErrors {
	if prefix == "" {
		return e
	}

	for _, err := range e {
		err.field = fmt.Sprintf("%s.%s", prefix, err.field)
	}
	return e
}

// Error renders all validation errors as one string.
func (e ValidationErrors) Error() string {
	if len(e) == 1 {
		return e[0].Error()
	}

	errs := make([]string, 0, len(e))
	for _, err := range e {
		errs = append(errs, err.Error())
	}

	return fmt.Sprintf("%d validation errors occurred:\n  %s", len(e), strings.Join(errs, "\n  "))
}

// Map converts validation errors to a map of field path to error string.
func (e ValidationErrors) Map() map[string]string {
	errs := make(map[string]string, len(e))
	for _, err := range e {
		errs[err.field] = err.Error()
	}
	return errs
}

//=============================================================================
// Helpers
//=============================================================================

// validationReply converts validation errors to a structured error reply.
func validationReply(errs ValidationErrors) Reply {
	rep := Reply{Success: false}
	if len(errs) == 1 {
		rep.Error = errs.Error()
		return rep
	}

	rep.Error = fmt.Sprintf("%d validation errors occurred", len(errs))
	rep.ErrorDetail = make(ErrorDetail, 0, len(errs))
	for _, verr := range errs {
		rep.ErrorDetail = append(rep.ErrorDetail, &DetailError{
			Field: verr.field,
			Error: verr.Error(),
		})
	}
	return rep
}

// fieldList joins field names for one-of style validation messages.
func fieldList(fields ...string) string {
	switch len(fields) {
	case 0:
		return ""
	case 1:
		return fields[0]
	case 2:
		return fmt.Sprintf("%s or %s", fields[0], fields[1])
	default:
		last := len(fields) - 1
		return fmt.Sprintf("%s, or %s", strings.Join(fields[0:last], ", "), fields[last])
	}
}

// isHTTPStatusCode returns true if code is in the valid HTTP status range.
func isHTTPStatusCode(code int) bool {
	return code >= 100 && code < 600
}
