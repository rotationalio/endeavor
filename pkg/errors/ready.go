package errors

import (
	"fmt"
	"strings"
)

func Readiness(errs ...error) error {
	err := make(ReadinessError, 0, len(errs))
	for _, e := range errs {
		if e != nil {
			err = append(err, e)
		}
	}

	if len(err) == 0 {
		return nil
	}
	return err
}

type ReadinessError []error

func (e ReadinessError) Error() string {
	if len(e) == 1 {
		return e[0].Error()
	}

	sb := &strings.Builder{}
	fmt.Fprintf(sb, "%d readiness errors occurred:\n", len(e))
	for _, err := range e {
		fmt.Fprintf(sb, "\t%s\n", err.Error())
	}
	return sb.String()
}

func (e ReadinessError) Unwrap() []error {
	return e
}
