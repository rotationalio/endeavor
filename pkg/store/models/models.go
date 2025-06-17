package models

import (
	"database/sql"
	"time"

	"go.rtnl.ai/ulid"
)

// BaseModel is the base model for all models in the database.
type BaseModel struct {
	ID       ulid.ULID
	Created  time.Time
	Modified time.Time
}

func (m *BaseModel) ULID() ulid.ULID {
	return m.ID
}

// Scanner is an interface for scanning fields from the database into the Go struct.
type Scanner interface {
	Scan(dest ...any) error
}

// Convert a string into a sql.NullString for database storage.
func NullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}
