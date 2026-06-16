package models

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

// CofferSecret stores opaque v1 envelope ciphertext for a logical secret keyed by (namespace, id).

type CofferSecret struct {
	Namespace  string    // The namespace for the secret
	ID         ulid.ULID // The ID of the secret
	Ciphertext []byte    // The ciphertext of the secret
	KeyID      []byte    // The key id of the secret
	Created    time.Time // The time the secret was created
	Modified   time.Time // The time the secret was modified
}

var (
	_ tidal.Model     = (*CofferSecret)(nil)
	_ tidal.Preparer  = (*CofferSecret)(nil)
	_ tidal.Validator = (*CofferSecret)(nil)
)

//
//===========================================================================
// Model Methods
//===========================================================================

var cofferSecretFields = [6]string{
	"namespace",
	"id",
	"ciphertext",
	"key_id",
	"created",
	"modified",
}

func (s *CofferSecret) Scan(op tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&s.Namespace,
		&s.ID,
		&s.Ciphertext,
		&s.KeyID,
		&s.Created,
		&s.Modified,
	)
}

func (s *CofferSecret) Fields(op tidal.Operation) []string {
	return cofferSecretFields[:]
}

func (s *CofferSecret) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "ciphertext", Value: s.Ciphertext},
			{Name: "key_id", Value: s.KeyID},
			{Name: "modified", Value: s.Modified},
			{Name: "namespace", Value: s.Namespace},
			{Name: "id", Value: s.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "namespace", Value: s.Namespace},
			{Name: "id", Value: s.ID},
			{Name: "ciphertext", Value: s.Ciphertext},
			{Name: "key_id", Value: s.KeyID},
			{Name: "created", Value: s.Created},
			{Name: "modified", Value: s.Modified},
		}
	}
}

func (s *CofferSecret) Prepare(op tidal.Operation) {
	switch op {
	case tidal.Create:
		if s.Created.IsZero() {
			s.Created = time.Now().UTC()
			s.Modified = s.Created
		}
	case tidal.Update:
		s.Modified = time.Now().UTC()
	}
}

func (s *CofferSecret) Validate(op tidal.Operation) (err error) {
	if op == tidal.Create && s.ID.IsZero() {
		return errors.Join(err, errors.New("coffer secret: id is required"))
	}
	return err
}
