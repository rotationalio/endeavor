package models

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
)

// CofferKey stores metadata for one coffer encryption key (no private material).
type CofferKey struct {
	KeyID         []byte       // The ID of the key
	Namespace     string       // The namespace for the key
	LockerEdition string       // The edition of the locker
	Shibboleth    []byte       // The shibboleth proof
	Active        bool         // True if this row is the active key for its namespace
	Retired       sql.NullTime // The time the key was retired
	Created       time.Time    // The time the key was created
}

var (
	_ tidal.Model     = (*CofferKey)(nil)
	_ tidal.Preparer  = (*CofferKey)(nil)
	_ tidal.Validator = (*CofferKey)(nil)
)

//===========================================================================
// Model Methods
//===========================================================================

var cofferKeyFields = [7]string{
	"key_id",
	"namespace",
	"locker",
	"shibboleth",
	"active",
	"retired",
	"created",
}

func (k *CofferKey) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&k.KeyID,
		&k.Namespace,
		&k.LockerEdition,
		&k.Shibboleth,
		&k.Active,
		&k.Retired,
		&k.Created,
	)
}

func (k *CofferKey) Fields(_ tidal.Operation) []string {
	return cofferKeyFields[:]
}

func (k *CofferKey) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "active", Value: k.Active},
			{Name: "retired", Value: k.Retired},
			{Name: "key_id", Value: k.KeyID},
		}
	default:
		return []sql.NamedArg{
			{Name: "key_id", Value: k.KeyID},
			{Name: "namespace", Value: k.Namespace},
			{Name: "locker", Value: k.LockerEdition},
			{Name: "shibboleth", Value: k.Shibboleth},
			{Name: "active", Value: k.Active},
			{Name: "retired", Value: k.Retired},
			{Name: "created", Value: k.Created},
		}
	}
}

func (k *CofferKey) Prepare(op tidal.Operation) {
	if op == tidal.Create && k.Created.IsZero() {
		k.Created = time.Now().UTC()
	}
}

func (k *CofferKey) Validate(op tidal.Operation) (err error) {
	if len(k.KeyID) == 0 {
		return errors.Join(err, errors.ErrKeyIDRequired)
	}

	switch op {
	case tidal.Create:
		if k.LockerEdition == "" {
			return errors.Join(err, errors.ErrLockerEditionRequired)
		}
		if len(k.Shibboleth) == 0 {
			return errors.Join(err, errors.ErrShibbolethRequired)
		}
	case tidal.Update:
		if !k.Retired.Valid {
			return errors.Join(err, errors.ErrRetiredRequired)
		}
	}
	return err
}
