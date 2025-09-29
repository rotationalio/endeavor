package models

import (
	"time"

	"go.rtnl.ai/ulid"
)

// BaseModel is the base model for all models in the database to manage IDs and
// timestamps consistently across all models.
type BaseModel struct {
	ID       ulid.ULID `json:"id"`
	Created  time.Time `json:"created"`
	Modified time.Time `json:"modified"`
}

// Scanner is an interface for *sql.Rows and *sql.Row so that models can implement how
// they scan fields into their struct without having to specify every field every time.
type Scanner interface {
	Scan(dest ...any) error
}
