package store

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
)

// Maps an ULID or string slug identifier to a [sql.NamedArg] for backend
// and CRUD lookups. Returns [errors.ErrInvalidIdentifier] if the input is not
// one of the expected types, [errors.ErrMissingID] if the input is zero.
func argumentFromID(ulidOrSlug any) (sql.NamedArg, error) {
	switch v := ulidOrSlug.(type) {
	case sql.NamedArg:
		return v, nil
	case ulid.ULID:
		if v.IsZero() {
			return sql.NamedArg{}, errors.ErrMissingID
		}
		return sql.NamedArg{Name: "id", Value: v}, nil
	case string:
		if v == "" {
			return sql.NamedArg{}, errors.ErrMissingID
		}
		return sql.NamedArg{Name: "slug", Value: v}, nil
	default:
		return sql.NamedArg{}, errors.ErrInvalidIdentifier
	}
}
