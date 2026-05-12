package models

import (
	"fmt"
	"time"

	"go.rtnl.ai/ulid"
)

// VaultSecret stores opaque v1 envelope ciphertext for a logical secret keyed by (namespace, id).
type VaultSecret struct {
	Namespace  string
	ID         ulid.ULID
	Ciphertext []byte
	Created    time.Time
	Modified   time.Time
}

// VaultSecret implements [Model].
var _ Model = (*VaultSecret)(nil)

// Prepare stamps timestamps for insert (created + modified) or touch modified
// on update. ID is required to be created prior to calling Prepare.
func (v *VaultSecret) Prepare() (created bool, err error) {
	if v.ID.IsZero() {
		return false, fmt.Errorf("vault secret: id is required")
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

// Scan reads one vault_secrets row in registry column order.
func (v *VaultSecret) Scan(s Scanner) error {
	return s.Scan(
		&v.Namespace,
		&v.ID,
		&v.Ciphertext,
		&v.Created,
		&v.Modified,
	)
}

// Params returns INSERT bind values matching the vault_secrets table definition.
func (v *VaultSecret) Params() []any {
	return []any{
		v.Namespace,
		v.ID,
		v.Ciphertext,
		v.Created,
		v.Modified,
	}
}

// UpdateParams returns bind values for ciphertext-only updates keyed by namespace and id.
func (v *VaultSecret) UpdateParams() []any {
	return []any{
		v.Ciphertext,
		v.Modified,
		v.Namespace,
		v.ID,
	}
}
