package models

import (
	"database/sql"
	"fmt"
	"time"
)

// CofferKey stores metadata for one coffer encryption key (no private material).
type CofferKey struct {
	KeyID         []byte
	Namespace     string
	LockerEdition string
	Shibboleth    []byte
	Retired       sql.NullTime
	Created       time.Time
}

// CofferKey implements [Model].
var _ Model = (*CofferKey)(nil)

// Prepare stamps Created on insert.
func (k *CofferKey) Prepare() (created bool, err error) {
	if len(k.KeyID) == 0 {
		return false, fmt.Errorf("coffer key: key_id is required")
	}
	if k.LockerEdition == "" {
		return false, fmt.Errorf("coffer key: locker_edition is required")
	}
	if len(k.Shibboleth) == 0 {
		return false, fmt.Errorf("coffer key: shibboleth is required")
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
		&k.KeyID,
		&k.Namespace,
		&k.LockerEdition,
		&k.Shibboleth,
		&k.Retired,
		&k.Created,
	)
}

// Params returns INSERT bind values matching the coffer_keys table definition.
func (k *CofferKey) Params() []any {
	return []any{
		k.KeyID,
		k.Namespace,
		k.LockerEdition,
		k.Shibboleth,
		k.Retired,
		k.Created,
	}
}

// UpdateParams returns bind values for key_id-keyed retire updates.
func (k *CofferKey) UpdateParams() []any {
	return []any{
		k.Retired,
		k.KeyID,
	}
}
