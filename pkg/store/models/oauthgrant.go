package models

import (
	"database/sql"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	oauthtypes "go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// OAuthGrant stores an owner's authorization to use a protected resource
// through a reusable OAuth client registration.
type OAuthGrant struct {
	tidal.BaseModel
	OwnerKind             oauthtypes.OwnerKind
	OwnerID               ulid.ULID
	OAuthClientID         ulid.ULID
	GrantType             oauthtypes.GrantType
	Resource              string
	TokenSecretID         ulid.NullULID
	Scopes                fields.NullStringArray
	TokenExpiry           sql.NullTime
	RefreshLeaseID        ulid.NullULID
	RefreshLeaseExpiresAt sql.NullTime
}

var (
	_ tidal.Model     = (*OAuthGrant)(nil)
	_ tidal.Preparer  = (*OAuthGrant)(nil)
	_ tidal.Validator = (*OAuthGrant)(nil)
)

var oauthGrantFields = [13]string{
	"id",
	"owner_kind",
	"owner_id",
	"oauth_client_id",
	"grant_type",
	"resource",
	"token_secret_id",
	"scopes",
	"token_expiry",
	"refresh_lease_id",
	"refresh_lease_expires_at",
	"created",
	"modified",
}

// Scan loads an OAuth grant from a database row.
func (o *OAuthGrant) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&o.ID,
		&o.OwnerKind,
		&o.OwnerID,
		&o.OAuthClientID,
		&o.GrantType,
		&o.Resource,
		&o.TokenSecretID,
		&o.Scopes,
		&o.TokenExpiry,
		&o.RefreshLeaseID,
		&o.RefreshLeaseExpiresAt,
		&o.Created,
		&o.Modified,
	)
}

// Fields returns the database columns represented by OAuthGrant.
func (o *OAuthGrant) Fields(_ tidal.Operation) []string {
	return oauthGrantFields[:]
}

// Params returns the named SQL parameters for creating or updating an OAuth grant.
func (o *OAuthGrant) Params(op tidal.Operation) []sql.NamedArg {
	if op == tidal.Update {
		return []sql.NamedArg{
			{Name: "owner_kind", Value: o.OwnerKind},
			{Name: "owner_id", Value: o.OwnerID},
			{Name: "oauth_client_id", Value: o.OAuthClientID},
			{Name: "grant_type", Value: o.GrantType},
			{Name: "resource", Value: o.Resource},
			{Name: "token_secret_id", Value: o.TokenSecretID},
			{Name: "scopes", Value: o.Scopes},
			{Name: "token_expiry", Value: o.TokenExpiry},
			{Name: "refresh_lease_id", Value: o.RefreshLeaseID},
			{Name: "refresh_lease_expires_at", Value: o.RefreshLeaseExpiresAt},
			{Name: "modified", Value: o.Modified},
			{Name: "id", Value: o.ID},
		}
	}
	return []sql.NamedArg{
		{Name: "id", Value: o.ID},
		{Name: "owner_kind", Value: o.OwnerKind},
		{Name: "owner_id", Value: o.OwnerID},
		{Name: "oauth_client_id", Value: o.OAuthClientID},
		{Name: "grant_type", Value: o.GrantType},
		{Name: "resource", Value: o.Resource},
		{Name: "token_secret_id", Value: o.TokenSecretID},
		{Name: "scopes", Value: o.Scopes},
		{Name: "token_expiry", Value: o.TokenExpiry},
		{Name: "refresh_lease_id", Value: o.RefreshLeaseID},
		{Name: "refresh_lease_expires_at", Value: o.RefreshLeaseExpiresAt},
		{Name: "created", Value: o.Created},
		{Name: "modified", Value: o.Modified},
	}
}

// Prepare normalizes the grant before it is persisted.
func (o *OAuthGrant) Prepare(op tidal.Operation) {
	switch op {
	case tidal.Create:
		if o.ID.IsZero() {
			o.ID = ulid.MakeSecure()
		}
		if o.Created.IsZero() {
			o.Created = fields.TimeNow()
		}
		if o.Modified.IsZero() {
			o.Modified = o.Created
		}
	case tidal.Update:
		o.Modified.Now()
	}
	o.Resource = strings.TrimSpace(o.Resource)
}

// Validate checks the required owner, client, and resource fields.
func (o *OAuthGrant) Validate(op tidal.Operation) error {
	err := o.BaseModel.Validate(op)
	if err != nil {
		return err
	}
	var (
		ownerKindErr error
		grantTypeErr error
	)
	if o.OwnerKind == oauthtypes.OwnerKindUnknown {
		ownerKindErr = errors.ErrNotNull
	}
	if strings.TrimSpace(string(o.GrantType)) == "" {
		grantTypeErr = errors.ErrNotNull
	}
	return joinValidation(err,
		ownerKindErr,
		grantTypeErr,
		requireNotZero(o.OwnerID, errors.ErrMissingID),
		requireNotZero(o.OAuthClientID, errors.ErrDBReference),
		requireNonEmpty(strings.TrimSpace(o.Resource)),
		requireMaxLength(o.Resource, maxVarchar2000),
	)
}

// Compare orders two OAuth grants by their persisted fields.
func (o *OAuthGrant) Compare(other *OAuthGrant) int {
	if o == nil || other == nil {
		if o == other {
			return 0
		}
		if o == nil {
			return -1
		}
		return 1
	}
	if c := o.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := CompareInt64(int64(o.OwnerKind), int64(other.OwnerKind)); c != 0 {
		return c
	}
	if c := o.OwnerID.Compare(other.OwnerID); c != 0 {
		return c
	}
	if c := o.OAuthClientID.Compare(other.OAuthClientID); c != 0 {
		return c
	}
	if c := strings.Compare(string(o.GrantType), string(other.GrantType)); c != 0 {
		return c
	}
	if c := strings.Compare(o.Resource, other.Resource); c != 0 {
		return c
	}
	if c := CompareNullULID(o.TokenSecretID, other.TokenSecretID); c != 0 {
		return c
	}
	if c := CompareNullStringArray(o.Scopes, other.Scopes); c != 0 {
		return c
	}
	if c := CompareNullTime(o.TokenExpiry, other.TokenExpiry); c != 0 {
		return c
	}
	if c := CompareNullULID(o.RefreshLeaseID, other.RefreshLeaseID); c != 0 {
		return c
	}
	return CompareNullTime(o.RefreshLeaseExpiresAt, other.RefreshLeaseExpiresAt)
}

// Equal reports whether two OAuth grants contain the same persisted values.
func (o *OAuthGrant) Equal(other *OAuthGrant) bool {
	return o == nil && other == nil || o != nil && other != nil && o.Compare(other) == 0
}
