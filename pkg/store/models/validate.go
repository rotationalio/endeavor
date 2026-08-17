package models

import (
	"database/sql"
	"math"

	"go.rtnl.ai/endeavor/pkg/errors"
)

const (
	maxVarchar2000 = 2000
	maxVarchar1024 = 1024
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

// requireSlugWhenName reports when a slug is expected for a non-empty name.
func requireSlugWhenName(name, slug string) error {
	if name != "" && slug == "" {
		return errors.ErrEmptySlug
	}
	return nil
}

// requireNotZero reports when a value with IsZero is in its zero state.
func requireNotZero(value interface{ IsZero() bool }, required error) error {
	if value.IsZero() {
		return required
	}
	return nil
}

// requireNotNull reports when a value with IsNull is in its null state.
func requireNotNull(value interface{ IsNull() bool }, required error) error {
	if value.IsNull() {
		return required
	}
	return nil
}

// requireFiniteFloat64 reports when a float64 is NaN or infinite.
func requireFiniteFloat64(value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return errors.ErrConstraint
	}
	return nil
}

// requireNullFloat64Finite reports when a nullable float64 is NaN or infinite.
func requireNullFloat64Finite(value sql.NullFloat64) error {
	if !value.Valid {
		return nil
	}
	return requireFiniteFloat64(value.Float64)
}
