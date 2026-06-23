package models

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
)

// CofferSecret stores opaque v1 envelope ciphertext for a logical secret keyed by (namespace, id).
type CofferSecret struct {
	tidal.BaseModel
	Namespace  string // The namespace for the secret
	Ciphertext []byte // The ciphertext of the secret
	KeyID      []byte // The key id of the secret
}

var (
	_ tidal.Model     = (*CofferSecret)(nil)
	_ tidal.Preparer  = (*CofferSecret)(nil)
	_ tidal.Validator = (*CofferSecret)(nil)
)

//===========================================================================
// Model Methods
//===========================================================================

var cofferSecretFields = [6]string{
	"id",
	"namespace",
	"ciphertext",
	"key_id",
	"created",
	"modified",
}

func (s *CofferSecret) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&s.ID,
		&s.Namespace,
		&s.Ciphertext,
		&s.KeyID,
		&s.Created,
		&s.Modified,
	)
}

func (s *CofferSecret) Fields(_ tidal.Operation) []string {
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
			{Name: "id", Value: s.ID},
			{Name: "namespace", Value: s.Namespace},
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
		now := time.Now().UTC()
		s.Created = now
		s.Modified = now
	case tidal.Update:
		s.Modified = time.Now().UTC()
	}
}

func (s *CofferSecret) Validate(op tidal.Operation) error {
	if op == tidal.Create && s.ID.IsZero() {
		return errors.ErrMissingID
	}
	return nil
}
