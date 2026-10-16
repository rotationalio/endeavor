package errors

import "go.rtnl.ai/x/validation"

// ValidationError appends optional field errors, omitting nil pointers before
// adapting them to the shared validator's error interface.
func ValidationError(err error, errs ...*validation.FieldError) error {
	fields := make([]error, 0, len(errs))
	for _, field := range errs {
		// A nil *FieldError becomes a non-nil error interface during conversion.
		if field != nil {
			fields = append(fields, field)
		}
	}
	return validation.Error(err, fields...)
}
