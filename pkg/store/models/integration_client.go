package models

import (
	"database/sql"
	"strings"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

// IntegrationClient binds an integration to a reusable OIDC client and owns
// the integration-specific token grant for one protected resource.
type IntegrationClient struct {
	tidal.BaseModel
	IntegrationID ulid.ULID
	OIDCClientID  ulid.ULID
	Resource      string
	TokenSecretID ulid.NullULID
	Scopes        fields.NullStringArray
	TokenExpiry   sql.NullTime

	// RefreshLease fields syncronize multiple concurrent token refresh attempts.
	RefreshLeaseID        ulid.NullULID
	RefreshLeaseExpiresAt sql.NullTime
}

var (
	_ tidal.Model     = (*IntegrationClient)(nil)
	_ tidal.Preparer  = (*IntegrationClient)(nil)
	_ tidal.Validator = (*IntegrationClient)(nil)
)

var integrationClientFields = [11]string{
	"id",
	"integration_id",
	"oidc_client_id",
	"resource",
	"token_secret_id",
	"scopes",
	"token_expiry",
	"refresh_lease_id",
	"refresh_lease_expires_at",
	"created",
	"modified",
}

func (i *IntegrationClient) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&i.ID,
		&i.IntegrationID,
		&i.OIDCClientID,
		&i.Resource,
		&i.TokenSecretID,
		&i.Scopes,
		&i.TokenExpiry,
		&i.RefreshLeaseID,
		&i.RefreshLeaseExpiresAt,
		&i.Created,
		&i.Modified,
	)
}

func (i *IntegrationClient) Fields(_ tidal.Operation) []string {
	return integrationClientFields[:]
}

func (i *IntegrationClient) Params(op tidal.Operation) []sql.NamedArg {
	if op == tidal.Update {
		return []sql.NamedArg{
			{Name: "integration_id", Value: i.IntegrationID},
			{Name: "oidc_client_id", Value: i.OIDCClientID},
			{Name: "resource", Value: i.Resource},
			{Name: "token_secret_id", Value: i.TokenSecretID},
			{Name: "scopes", Value: i.Scopes},
			{Name: "token_expiry", Value: i.TokenExpiry},
			{Name: "refresh_lease_id", Value: i.RefreshLeaseID},
			{Name: "refresh_lease_expires_at", Value: i.RefreshLeaseExpiresAt},
			{Name: "modified", Value: i.Modified},
			{Name: "id", Value: i.ID},
		}
	}
	return []sql.NamedArg{
		{Name: "id", Value: i.ID},
		{Name: "integration_id", Value: i.IntegrationID},
		{Name: "oidc_client_id", Value: i.OIDCClientID},
		{Name: "resource", Value: i.Resource},
		{Name: "token_secret_id", Value: i.TokenSecretID},
		{Name: "scopes", Value: i.Scopes},
		{Name: "token_expiry", Value: i.TokenExpiry},
		{Name: "refresh_lease_id", Value: i.RefreshLeaseID},
		{Name: "refresh_lease_expires_at", Value: i.RefreshLeaseExpiresAt},
		{Name: "created", Value: i.Created},
		{Name: "modified", Value: i.Modified},
	}
}

func (i *IntegrationClient) Prepare(op tidal.Operation) {
	i.BaseModel.Prepare(op)
}

func (i *IntegrationClient) Validate(op tidal.Operation) error {
	err := i.BaseModel.Validate(op)
	if err != nil {
		return err
	}
	return joinValidation(err,
		requireNotZero(i.IntegrationID, errors.ErrDBReference),
		requireNotZero(i.OIDCClientID, errors.ErrDBReference),
		requireNonEmpty(strings.TrimSpace(i.Resource)),
		requireMaxLength(i.Resource, maxVarchar2000),
	)
}

func (i *IntegrationClient) Compare(other *IntegrationClient) int {
	if i == nil || other == nil {
		if i == other {
			return 0
		}
		if i == nil {
			return -1
		}
		return 1
	}
	if c := i.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	if c := i.IntegrationID.Compare(other.IntegrationID); c != 0 {
		return c
	}
	if c := i.OIDCClientID.Compare(other.OIDCClientID); c != 0 {
		return c
	}
	if c := strings.Compare(i.Resource, other.Resource); c != 0 {
		return c
	}
	if c := CompareNullULID(i.TokenSecretID, other.TokenSecretID); c != 0 {
		return c
	}
	if c := CompareNullStringArray(i.Scopes, other.Scopes); c != 0 {
		return c
	}
	if c := CompareNullTime(i.TokenExpiry, other.TokenExpiry); c != 0 {
		return c
	}
	if c := CompareNullULID(i.RefreshLeaseID, other.RefreshLeaseID); c != 0 {
		return c
	}
	return CompareNullTime(i.RefreshLeaseExpiresAt, other.RefreshLeaseExpiresAt)
}

func (i *IntegrationClient) Equal(other *IntegrationClient) bool {
	return i == nil && other == nil || i != nil && other != nil && i.Compare(other) == 0
}
