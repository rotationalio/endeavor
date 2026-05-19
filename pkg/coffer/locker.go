package coffer

// Locker schema dispatcher: the single place this binary records which
// persisted coffer locker schemas it can read and which schema it mints for
// newly bootstrapped generations.
//
// Schema rollout model:
//
//   - lockerFromRow accepts any schema this binary knows how to READ. A row
//     whose Locker column names an unknown schema returns
//     [ErrUnsupportedLockerSchema] so operators know to upgrade Endeavor.
//   - freshMaterial mints NEW key material under exactly one schema; the
//     [CurrentLockerSchema] constant pins which one. Bumping the constant
//     is part of any schema upgrade and should ship in a release AFTER all
//     deployed binaries can already READ the new schema.

import (
	"encoding/json"
	"fmt"

	cofferv1 "go.rtnl.ai/endeavor/pkg/coffer/v1"
	models "go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/x/purser"
)

// CurrentLockerSchema is the locker schema used when bootstrapping new
// coffer key generations from this binary. Bumping this constant rolls
// forward the at-rest schema for any NEW generations; existing rows keep
// the schema recorded in coffer_keys.locker.
const CurrentLockerSchema = cofferv1.Name

// Material is the shared shape returned by [freshMaterial] for any locker
// schema; it carries everything bootstrap needs to persist a new coffer_keys
// row. The Locker is the derived [purser.Locker]; Salt and DeriveParams are
// the bytes that get stored alongside it.
type Material struct {
	Locker       purser.Locker
	Salt         []byte
	DeriveParams json.RawMessage
}

// lockerFromRow rebuilds a [purser.Locker] from a coffer_keys row. The
// switch here is the canonical list of locker schemas this binary can READ;
// add new versions by appending a case below. Returns an error wrapping
// [ErrUnsupportedLockerSchema] when row.Locker is unknown to this binary.
func lockerFromRow(password []byte, row *models.CofferKey) (purser.Locker, error) {
	switch row.Locker {
	case cofferv1.Name:
		return cofferv1.DeriveFromRaw(password, row.Salt, row.DeriveParams)
	default:
		return nil, fmt.Errorf(
			"%w: coffer_keys row for generation %d uses locker schema %q; "+
				"upgrade this Endeavor binary to a release that supports schema %q",
			ErrUnsupportedLockerSchema, row.Generation, row.Locker, row.Locker,
		)
	}
}

// freshMaterial mints a brand-new locker + salt + derive_params for schema.
// The switch here is the canonical list of locker schemas this binary can
// BOOTSTRAP; in practice callers should pass [CurrentLockerSchema].
func freshMaterial(schema string, password []byte) (Material, error) {
	switch schema {
	case cofferv1.Name:
		m, err := cofferv1.Fresh(password)
		if err != nil {
			return Material{}, err
		}
		return Material{
			Locker:       m.Locker,
			Salt:         m.Salt,
			DeriveParams: m.DeriveParams,
		}, nil
	default:
		return Material{}, fmt.Errorf(
			"%w: cannot bootstrap a coffer key under schema %q with this binary",
			ErrUnsupportedLockerSchema, schema,
		)
	}
}
