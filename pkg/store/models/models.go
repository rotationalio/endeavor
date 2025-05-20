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
