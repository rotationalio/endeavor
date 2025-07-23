package models

import (
	"database/sql"
	"time"

	"go.rtnl.ai/ulid"
)

// BaseModel is the base model for all models in the database.
type BaseModel struct {
	ID       ulid.ULID `json:"id"`
	Created  time.Time `json:"created"`
	Modified time.Time `json:"modified"`
}

func (m *BaseModel) ULID() ulid.ULID {
	return m.ID
}

// DocumentModel is the base model for models stored as documents in a key-value store.
type DocumentModel struct {
	ID       string
	Created  time.Time
	Modified time.Time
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

// Convert an int64 into a sql.NullInt64 for database storage.
func NullInt64(i int64) sql.NullInt64 {
	return sql.NullInt64{Int64: i, Valid: true}
}

// Convert a float64 into a sql.NullFloat64 for database storage.
func NullFloat64(f float64) sql.NullFloat64 {
	return sql.NullFloat64{Float64: f, Valid: true}
}

// Convert a time.Time into a sql.NullTime for database storage.
func NullTime(t time.Time) sql.NullTime {
	return sql.NullTime{Time: t, Valid: true}
}
