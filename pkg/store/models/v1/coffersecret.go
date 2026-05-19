package models

import (
	"fmt"
	"time"

	"go.rtnl.ai/ulid"
)

// CofferSecret stores opaque v1 envelope ciphertext for a logical secret keyed by (namespace, id).
type CofferSecret struct {
	Namespace  string
	ID         ulid.ULID
	Ciphertext []byte
	Created    time.Time
	Modified   time.Time
}

// CofferSecret implements [Model].
var _ Model = (*CofferSecret)(nil)

// Prepare stamps timestamps for insert (created + modified) or touch modified
// on update. ID is required to be created prior to calling Prepare.
func (v *CofferSecret) Prepare() (created bool, err error) {
	if v.ID.IsZero() {
		return false, fmt.Errorf("coffer secret: id is required")
	}
	now := time.Now().UTC()
	if v.Created.IsZero() {
		v.Created = now
		v.Modified = now
		return true, nil
	}
	v.Modified = now
	return false, nil
}

// Scan reads one coffer_secrets row in registry column order.
func (v *CofferSecret) Scan(s Scanner) error {
	return s.Scan(
		&v.Namespace,
		&v.ID,
		&v.Ciphertext,
		&v.Created,
		&v.Modified,
	)
}

// Params returns INSERT bind values matching the coffer_secrets table definition.
func (v *CofferSecret) Params() []any {
	return []any{
		v.Namespace,
		v.ID,
		v.Ciphertext,
		v.Created,
		v.Modified,
	}
}

// UpdateParams returns bind values for ciphertext-only updates keyed by namespace and id.
func (v *CofferSecret) UpdateParams() []any {
	return []any{
		v.Ciphertext,
		v.Modified,
		v.Namespace,
		v.ID,
	}
}
