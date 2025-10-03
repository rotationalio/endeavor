package utils

import (
	"database/sql/driver"
	"slices"

	"go.rtnl.ai/ulid"
)

// NullULID is a ULID that can be NULL similar to sql.NullString so that zero ULIDs can
// be stored in postgres as NULL.
type NullULID struct {
	ULID  ulid.ULID
	Valid bool // Valid is true if ULID is not NULL
}

func (u *NullULID) Scan(value any) error {
	if value == nil {
		u.ULID, u.Valid = ulid.ULID{}, false
		return nil
	}
	u.Valid = true
	return u.ULID.Scan(value)
}

func (u NullULID) Value() (driver.Value, error) {
	if !u.Valid {
		return nil, nil
	}
	return u.ULID.Value()
}

func (u NullULID) String() string {
	if !u.Valid {
		return ""
	}
	return u.ULID.String()
}

// Remove a ULID from a slice of ULIDs.
func RemoveULID(ulids []ulid.ULID, id ulid.ULID) []ulid.ULID {
	return slices.DeleteFunc(ulids, func(x ulid.ULID) bool {
		return id.Compare(x) == 0
	})
}
