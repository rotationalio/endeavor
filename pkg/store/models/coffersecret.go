package models

import (
	"bytes"
	"database/sql"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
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
		if s.Created.IsZero() {
			s.Created = fields.TimeNow()
			s.Modified = s.Created
		}
	case tidal.Update:
		s.Modified.Now()
	}
}

func (s *CofferSecret) Validate(op tidal.Operation) error {
	if op == tidal.Create && s.ID.IsZero() {
		return errors.ErrMissingID
	}
	return nil
}

// Compare provides a stable total ordering over all persisted CofferSecret fields.
func (s *CofferSecret) Compare(other *CofferSecret) int {
	if s == nil || other == nil {
		if s == other {
			return 0
		}
		if s == nil {
			return -1
		}
		return 1
	}

	if c := s.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := strings.Compare(s.Namespace, other.Namespace); c != 0 {
		return c
	}
	if c := bytes.Compare(s.Ciphertext, other.Ciphertext); c != 0 {
		return c
	}
	if c := bytes.Compare(s.KeyID, other.KeyID); c != 0 {
		return c
	}
	if c := s.Created.Compare(other.Created); c != 0 {
		return c
	}
	return s.Modified.Compare(other.Modified)
}

// Equal reports whether two CofferSecret values are field-for-field identical.
func (s *CofferSecret) Equal(other *CofferSecret) bool {
	if s == nil || other == nil {
		return s == other
	}
	return s.Compare(other) == 0
}
