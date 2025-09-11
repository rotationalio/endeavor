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

// Initialize a new BaseModel to prepare for creation in the database.
func (m *BaseModel) Create() {
	m.ID = ulid.Make()
	m.Created = time.Now()
	m.Modified = m.Created
}

// Update timestamps using an existing BaseModel.
func (m *BaseModel) Update(existing BaseModel) {
	m.Created = existing.Created
	m.Modified = time.Now()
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
