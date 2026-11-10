package api

import (
	"net/url"
	"sync"
	"time"

	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/validation"
)

//===========================================
// Server origin
//===========================================

// The server's origin URL; set with [SetOrigin], get with [GetOrigin].
var origin struct {
	sync.RWMutex
	url.URL
}

// SetOrigin configures the server's API origin URL.
func SetOrigin(rawOrigin string) (err error) {
	origin.Lock()
	defer origin.Unlock()
	var u *url.URL
	if u, err = url.Parse(rawOrigin); err != nil {
		return err
	}
	origin.URL = *u
	return nil
}

// GetOrigin returns the configured server origin URL.
func GetOrigin() *url.URL {
	origin.RLock()
	defer origin.RUnlock()
	u := origin.URL
	return &u
}

//===========================================
// Shared APIv2 reply primitives
//===========================================

// Reply contains standard fields for generic API replies.
type Reply struct {
	Success     bool        `json:"success"`
	Error       string      `json:"error,omitempty"`
	ErrorCode   string      `json:"error_code,omitempty"`
	ErrorDetail ErrorDetail `json:"error_detail,omitempty"`
}

// StatusReply is returned on status requests.
type StatusReply struct {
	Status  string `json:"status"`
	Uptime  string `json:"uptime,omitempty"`
	Version string `json:"version,omitempty"`
}

type DTO struct {
	ID       ulid.ULID `json:"id,omitzero,omitempty"`       // readonly field
	Created  time.Time `json:"created,omitzero,omitempty"`  // readonly field
	Modified time.Time `json:"modified,omitzero,omitempty"` // readonly field
}

func (d *DTO) Validate(method string) (err error) {
	if !d.ID.IsZero() {
		err = validation.Error(err, validation.ReadOnly("id"))
	}
	if !d.Created.IsZero() {
		err = validation.Error(err, validation.ReadOnly("created"))
	}
	if !d.Modified.IsZero() {
		err = validation.Error(err, validation.ReadOnly("modified"))
	}
	return err
}

func (d *DTO) IsZero() bool {
	return d == nil || (d.ID.IsZero() && d.Created.IsZero() && d.Modified.IsZero())
}

//===========================================
// Shared private helpers
//===========================================

// Merges a single ULID and a slice of ULIDs, removing duplicates.
func mergeIDs(single ulid.ULID, multiple []ulid.ULID) []ulid.ULID {
	ids := make([]ulid.ULID, 0, len(multiple)+1)
	seen := make(map[ulid.ULID]struct{}, len(multiple)+1)
	add := func(id ulid.ULID) {
		if id.IsZero() {
			return
		}
		if _, ok := seen[id]; ok {
			return
		}
		seen[id] = struct{}{}
		ids = append(ids, id)
	}

	add(single)
	for _, id := range multiple {
		add(id)
	}
	return ids
}
