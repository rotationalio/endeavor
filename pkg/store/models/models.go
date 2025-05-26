package models

import (
	"time"

	"go.rtnl.ai/ulid"
)

// BaseModel is the base model for all models in the database.
type BaseModel struct {
	ID       ulid.ULID
	Created  time.Time
	Modified time.Time
}

// Scanner is an interface for scanning fields from the database into the Go struct.
type Scanner interface {
	Scan(dest ...any) error
}
