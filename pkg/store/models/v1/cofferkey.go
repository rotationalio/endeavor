package models

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// CofferKey stores key derivation metadata for one coffer generation.
type CofferKey struct {
	Generation   int
	Locker       string
	KeyID        []byte
	Salt         []byte
	DeriveParams json.RawMessage
	Retired      sql.NullTime
	Created      time.Time
}

// CofferKey implements [Model].
var _ Model = (*CofferKey)(nil)

// Prepare stamps Created on insert.
func (k *CofferKey) Prepare() (created bool, err error) {
	if k.Generation <= 0 {
		return false, fmt.Errorf("coffer key: generation must be positive")
	}
	if k.Locker == "" {
		return false, fmt.Errorf("coffer key: locker is required")
	}
	if len(k.KeyID) == 0 {
		return false, fmt.Errorf("coffer key: key_id is required")
	}
	if len(k.Salt) == 0 {
		return false, fmt.Errorf("coffer key: salt is required")
	}
	if len(k.DeriveParams) == 0 {
		return false, fmt.Errorf("coffer key: derive_params is required")
	}
	if k.Created.IsZero() {
		k.Created = time.Now().UTC()
		return true, nil
	}
	return false, nil
}

// Scan reads one coffer_keys row in registry column order.
func (k *CofferKey) Scan(s Scanner) error {
	return s.Scan(
		&k.Generation,
		&k.Locker,
		&k.KeyID,
		&k.Salt,
		&k.DeriveParams,
		&k.Retired,
		&k.Created,
	)
}

// Params returns INSERT bind values matching the coffer_keys table definition.
func (k *CofferKey) Params() []any {
	return []any{
		k.Generation,
		k.Locker,
		k.KeyID,
		k.Salt,
		k.DeriveParams,
		k.Retired,
		k.Created,
	}
}

// UpdateParams returns bind values for generation-keyed updates (retire uses bespoke SQL).
func (k *CofferKey) UpdateParams() []any {
	return []any{
		k.Retired,
		k.Generation,
	}
}
