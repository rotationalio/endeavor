package models

import (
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
