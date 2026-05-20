// Package v1 implements Endeavor's v1 coffer locker schema.
//
// The schema name is stored in coffer_keys.locker. Derivation parameters are
// stored as JSONB in coffer_keys.derive_params, and lockers are derived from a
// password, salt, and those parameters via go.rtnl.ai/x/purser/locker/v1.
package v1

import (
	"encoding/json"
	"fmt"

	"go.rtnl.ai/x/purser"
	"go.rtnl.ai/x/purser/keyring"
	lockerv1 "go.rtnl.ai/x/purser/locker/v1"
)

// Name is the schema tag stored in coffer_keys.locker for v1 envelopes.
const Name = "v1"

// MaterialV1 contains all generated metadata needed to persist a new coffer key
// for v1; it mirrors the [coffer.Material] type to prevent circular imports.
type MaterialV1 struct {
	Locker       purser.Locker
	Salt         []byte
	Params       keyring.Params
	DeriveParams json.RawMessage
}

// deriveParams is the JSON shape stored in coffer_keys.derive_params for the
// v1 locker; mirrors [keyring.Params] but is decoupled from the upstream struct.
type deriveParams struct {
	Iterations uint32 `json:"iterations"`
	MemoryKiB  uint32 `json:"memory_kib"`
	Threads    uint8  `json:"threads"`
}

// Fresh generates a new salt, derives a v1 locker from password, and returns
// the marshaled JSONB derive_params alongside it. On error, generated salt
// material is zeroed before being discarded.
func Fresh(password []byte) (m MaterialV1, err error) {
	m.Params = keyring.MemoryConstrainedParams()
	if m.Salt, err = keyring.RandSalt(); err != nil {
		return MaterialV1{}, err
	}
	if m.Locker, err = Derive(password, m.Salt, m.Params); err != nil {
		purser.Zero(m.Salt)
		return MaterialV1{}, err
	}
	if m.DeriveParams, err = MarshalParams(m.Params); err != nil {
		purser.Zero(m.Salt)
		return MaterialV1{}, err
	}
	return m, nil
}

// Derive returns a v1 [purser.Locker] derived from password and salt under the
// provided params; salt length is checked against [keyring.SaltBytes].
func Derive(password, salt []byte, params keyring.Params) (purser.Locker, error) {
	if len(salt) == 0 {
		return nil, ErrEmptySalt
	}
	if len(salt) != keyring.SaltBytes {
		return nil, ErrSaltLength
	}
	return lockerv1.FromPassword(password, salt, params)
}

// DeriveFromRaw decodes derive_params JSONB and derives a v1 [purser.Locker].
func DeriveFromRaw(password, salt []byte, raw json.RawMessage) (purser.Locker, error) {
	params, err := UnmarshalParams(raw)
	if err != nil {
		return nil, err
	}
	return Derive(password, salt, params)
}

// MarshalParams encodes p as the JSON shape persisted in coffer_keys.
func MarshalParams(p keyring.Params) (json.RawMessage, error) {
	b, err := json.Marshal(deriveParams{
		Iterations: p.Iterations,
		MemoryKiB:  p.MemoryKiB,
		Threads:    p.Threads,
	})
	if err != nil {
		return nil, err
	}
	return b, nil
}

// UnmarshalParams decodes a coffer_keys.derive_params payload and rejects
// obviously invalid values (e.g. threads = 0).
func UnmarshalParams(raw json.RawMessage) (keyring.Params, error) {
	var p deriveParams
	if err := json.Unmarshal(raw, &p); err != nil {
		return keyring.Params{}, fmt.Errorf("%w: %w", ErrParamsDecode, err)
	}
	if p.Threads < 1 {
		return keyring.Params{}, fmt.Errorf("%w: threads must be >= 1", ErrParamsInvalid)
	}
	return keyring.Params{
		Iterations: p.Iterations,
		MemoryKiB:  p.MemoryKiB,
		Threads:    p.Threads,
	}, nil
}
