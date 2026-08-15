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

// OIDCClient stores reusable issuer and client-registration metadata. OAuth
// token secrets and resource client scopes are stored separately (such as
// in [IntegrationClient]). OAuth flows are stored as [OAuthFlow].
type OIDCClient struct {
	tidal.BaseModel
	Issuer               string
	ClientID             sql.NullString
	ClientSecretID       ulid.NullULID
	Registration         oauthtypes.RegistrationType
	AuthEndpoint         sql.NullString
	TokenEndpoint        sql.NullString
	RegistrationEndpoint sql.NullString
	Scopes               fields.NullStringArray
}

var (
	_ tidal.Model     = (*OIDCClient)(nil)
	_ tidal.Preparer  = (*OIDCClient)(nil)
	_ tidal.Validator = (*OIDCClient)(nil)
)

var oidcClientFields = [11]string{
	"id",
	"issuer",
	"client_id",
	"client_secret_id",
	"registration",
	"auth_endpoint",
	"token_endpoint",
	"registration_endpoint",
	"scopes",
	"created",
	"modified",
}

func (o *OIDCClient) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&o.ID,
		&o.Issuer,
		&o.ClientID,
		&o.ClientSecretID,
		&o.Registration,
		&o.AuthEndpoint,
		&o.TokenEndpoint,
		&o.RegistrationEndpoint,
		&o.Scopes,
		&o.Created,
		&o.Modified,
	)
}

func (o *OIDCClient) Fields(_ tidal.Operation) []string {
	return oidcClientFields[:]
}

func (o *OIDCClient) Params(op tidal.Operation) []sql.NamedArg {
	if op == tidal.Update {
		return []sql.NamedArg{
			{Name: "issuer", Value: o.Issuer},
			{Name: "client_id", Value: o.ClientID},
			{Name: "client_secret_id", Value: o.ClientSecretID},
			{Name: "registration", Value: o.Registration},
			{Name: "auth_endpoint", Value: o.AuthEndpoint},
			{Name: "token_endpoint", Value: o.TokenEndpoint},
			{Name: "registration_endpoint", Value: o.RegistrationEndpoint},
			{Name: "scopes", Value: o.Scopes},
			{Name: "modified", Value: o.Modified},
			{Name: "id", Value: o.ID},
		}
	}
	return []sql.NamedArg{
		{Name: "id", Value: o.ID},
		{Name: "issuer", Value: o.Issuer},
		{Name: "client_id", Value: o.ClientID},
		{Name: "client_secret_id", Value: o.ClientSecretID},
		{Name: "registration", Value: o.Registration},
		{Name: "auth_endpoint", Value: o.AuthEndpoint},
		{Name: "token_endpoint", Value: o.TokenEndpoint},
		{Name: "registration_endpoint", Value: o.RegistrationEndpoint},
		{Name: "scopes", Value: o.Scopes},
		{Name: "created", Value: o.Created},
		{Name: "modified", Value: o.Modified},
	}
}

func (o *OIDCClient) Prepare(op tidal.Operation) {
	o.BaseModel.Prepare(op)
	o.Issuer = strings.TrimSpace(o.Issuer)
}

func (o *OIDCClient) Validate(op tidal.Operation) error {
	err := o.BaseModel.Validate(op)
	if err != nil {
		return err
	}
	var registrationErr error
	if o.Registration == oauthtypes.RegistrationTypeUnknown {
		registrationErr = errors.ErrNotNull
	}
	return joinValidation(err,
		requireNonEmpty(o.Issuer),
		requireMaxLength(o.Issuer, maxVarchar2000),
		requireNullStringMaxLength(o.ClientID, maxVarchar1024),
		requireNullStringMaxLength(o.AuthEndpoint, maxVarchar2000),
		requireNullStringMaxLength(o.TokenEndpoint, maxVarchar2000),
		requireNullStringMaxLength(o.RegistrationEndpoint, maxVarchar2000),
		registrationErr,
	)
}

func (o *OIDCClient) Compare(other *OIDCClient) int {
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
	if c := strings.Compare(o.Issuer, other.Issuer); c != 0 {
		return c
	}
	if c := CompareNullString(o.ClientID, other.ClientID); c != 0 {
		return c
	}
	if c := CompareNullULID(o.ClientSecretID, other.ClientSecretID); c != 0 {
		return c
	}
	if c := CompareInt64(int64(o.Registration), int64(other.Registration)); c != 0 {
		return c
	}
	if c := CompareNullString(o.AuthEndpoint, other.AuthEndpoint); c != 0 {
		return c
	}
	if c := CompareNullString(o.TokenEndpoint, other.TokenEndpoint); c != 0 {
		return c
	}
	if c := CompareNullString(o.RegistrationEndpoint, other.RegistrationEndpoint); c != 0 {
		return c
	}
	return CompareNullStringArray(o.Scopes, other.Scopes)
}

func (o *OIDCClient) Equal(other *OIDCClient) bool {
	return o == nil && other == nil || o != nil && other != nil && o.Compare(other) == 0
}
