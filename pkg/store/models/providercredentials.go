package models

import (
	"database/sql"
	"strings"

	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// ProviderCredential
//=============================================================================

// ProviderCredential is an association between a provider and a coffer secret.
type ProviderCredential struct {
	ProviderID ulid.ULID
	SecretID   ulid.ULID
	Name       string
	AuthType   auth.Type
	IsDefault  bool
	SelfHosted bool
	LastUsed   fields.Timestamp
	Created    fields.Timestamp
	Modified   fields.Timestamp
	Status     types.Status
}

var (
	_ tidal.Model    = (*ProviderCredential)(nil)
	_ tidal.Preparer = (*ProviderCredential)(nil)
)

var providerCredentialFields = [10]string{
	"provider_id",
	"secret_id",
	"name",
	"auth_type",
	"is_default",
	"self_hosted",
	"last_used",
	"status",
	"created",
	"modified",
}

// Scan reads a provider_credentials row from the database.
func (p *ProviderCredential) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&p.ProviderID,
		&p.SecretID,
		&p.Name,
		&p.AuthType,
		&p.IsDefault,
		&p.SelfHosted,
		&p.LastUsed,
		&p.Status,
		&p.Created,
		&p.Modified,
	)
}

// Fields returns the provider_credentials columns for the given operation.
func (p *ProviderCredential) Fields(_ tidal.Operation) []string {
	return providerCredentialFields[:]
}

// Params returns named arguments for insert and update operations.
func (p *ProviderCredential) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "name", Value: p.Name},
			{Name: "auth_type", Value: p.AuthType},
			{Name: "is_default", Value: p.IsDefault},
			{Name: "self_hosted", Value: p.SelfHosted},
			{Name: "last_used", Value: p.LastUsed},
			{Name: "status", Value: p.Status},
			{Name: "modified", Value: p.Modified},
			{Name: "provider_id", Value: p.ProviderID},
			{Name: "secret_id", Value: p.SecretID},
		}
	default:
		return []sql.NamedArg{
			{Name: "provider_id", Value: p.ProviderID},
			{Name: "secret_id", Value: p.SecretID},
			{Name: "name", Value: p.Name},
			{Name: "auth_type", Value: p.AuthType},
			{Name: "is_default", Value: p.IsDefault},
			{Name: "self_hosted", Value: p.SelfHosted},
			{Name: "last_used", Value: p.LastUsed},
			{Name: "status", Value: p.Status},
			{Name: "created", Value: p.Created},
			{Name: "modified", Value: p.Modified},
		}
	}
}

// Prepare sets timestamps and defaults before persistence.
func (p *ProviderCredential) Prepare(op tidal.Operation) {
	switch op {
	case tidal.Create:
		if p.Created.IsZero() {
			p.Created = fields.TimeNow()
		}
		if p.Modified.IsZero() {
			p.Modified = p.Created
		}
	case tidal.Update:
		p.Modified.Now()
	}
}

// Compare provides a stable total ordering over all persisted ProviderCredential fields.
func (p *ProviderCredential) Compare(other *ProviderCredential) int {
	if p == nil || other == nil {
		if p == other {
			return 0
		}
		if p == nil {
			return -1
		}
		return 1
	}
	if c := p.ProviderID.Compare(other.ProviderID); c != 0 {
		return c
	}
	if c := p.SecretID.Compare(other.SecretID); c != 0 {
		return c
	}
	if c := strings.Compare(p.Name, other.Name); c != 0 {
		return c
	}
	if c := CompareInt64(int64(p.AuthType), int64(other.AuthType)); c != 0 {
		return c
	}
	if c := CompareBool(p.IsDefault, other.IsDefault); c != 0 {
		return c
	}
	if c := CompareBool(p.SelfHosted, other.SelfHosted); c != 0 {
		return c
	}
	if c := p.LastUsed.Compare(other.LastUsed); c != 0 {
		return c
	}
	if c := CompareInt64(int64(p.Status), int64(other.Status)); c != 0 {
		return c
	}
	if c := p.Created.Compare(other.Created); c != 0 {
		return c
	}
	return p.Modified.Compare(other.Modified)
}

// Equal reports whether two ProviderCredential values are field-for-field identical.
func (p *ProviderCredential) Equal(other *ProviderCredential) bool {
	if p == nil || other == nil {
		return p == other
	}
	return p.Compare(other) == 0
}
