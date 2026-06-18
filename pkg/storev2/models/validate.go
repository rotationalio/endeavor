package models

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
)

const (
	maxVarchar2000 = 2000
	maxVarchar512  = 512
	maxVarchar256  = 256
	maxVarchar64   = 64
)

// joinValidation merges validation errors into err.
func joinValidation(err error, checks ...error) error {
	for _, check := range checks {
		if check != nil {
			err = errors.Join(err, check)
		}
	}
	return err
}

// requireNonEmpty reports when a NOT NULL column would receive an empty string.
func requireNonEmpty(value string) error {
	if value == "" {
		return errors.ErrNotNull
	}
	return nil
}

// requireMaxLength reports when a VARCHAR column would exceed its limit.
func requireMaxLength(value string, max int) error {
	if len(value) > max {
		return errors.ErrConstraint
	}
	return nil
}

// requireNullStringMaxLength reports when a nullable VARCHAR column exceeds its limit.
func requireNullStringMaxLength(value sql.NullString, max int) error {
	if value.Valid && len(value.String) > max {
		return errors.ErrConstraint
	}
	return nil
}
