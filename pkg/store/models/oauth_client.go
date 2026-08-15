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

// OAuthClient stores reusable issuer and client-registration metadata. OAuth
// token secrets and resource grant scopes are stored separately in [OAuthGrant].
// OAuth flows are stored as [OAuthFlow].
type OAuthClient struct {
	tidal.BaseModel
	Issuer                  string
	ClientID                sql.NullString
	ClientSecretID          ulid.NullULID
	Registration            oauthtypes.RegistrationType
	AuthEndpoint            sql.NullString
	TokenEndpoint           sql.NullString
	RegistrationEndpoint    sql.NullString
	TokenEndpointAuthMethod sql.NullString
	Scopes                  fields.NullStringArray
}

var (
	_ tidal.Model     = (*OAuthClient)(nil)
	_ tidal.Preparer  = (*OAuthClient)(nil)
	_ tidal.Validator = (*OAuthClient)(nil)
)

var oauthClientFields = [12]string{
	"id",
	"issuer",
	"client_id",
	"client_secret_id",
	"registration",
	"auth_endpoint",
	"token_endpoint",
	"registration_endpoint",
	"token_endpoint_auth_method",
	"scopes",
	"created",
	"modified",
}

func (o *OAuthClient) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&o.ID,
		&o.Issuer,
		&o.ClientID,
		&o.ClientSecretID,
		&o.Registration,
		&o.AuthEndpoint,
		&o.TokenEndpoint,
		&o.RegistrationEndpoint,
		&o.TokenEndpointAuthMethod,
		&o.Scopes,
		&o.Created,
		&o.Modified,
	)
}

func (o *OAuthClient) Fields(_ tidal.Operation) []string {
	return oauthClientFields[:]
}

func (o *OAuthClient) Params(op tidal.Operation) []sql.NamedArg {
	if op == tidal.Update {
		return []sql.NamedArg{
			{Name: "issuer", Value: o.Issuer},
			{Name: "client_id", Value: o.ClientID},
			{Name: "client_secret_id", Value: o.ClientSecretID},
			{Name: "registration", Value: o.Registration},
			{Name: "auth_endpoint", Value: o.AuthEndpoint},
			{Name: "token_endpoint", Value: o.TokenEndpoint},
			{Name: "registration_endpoint", Value: o.RegistrationEndpoint},
			{Name: "token_endpoint_auth_method", Value: o.TokenEndpointAuthMethod},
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
		{Name: "token_endpoint_auth_method", Value: o.TokenEndpointAuthMethod},
		{Name: "scopes", Value: o.Scopes},
		{Name: "created", Value: o.Created},
		{Name: "modified", Value: o.Modified},
	}
}

func (o *OAuthClient) Prepare(op tidal.Operation) {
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
	o.Issuer = strings.TrimSpace(o.Issuer)
}

func (o *OAuthClient) Validate(op tidal.Operation) error {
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
		requireNullStringMaxLength(o.TokenEndpointAuthMethod, maxVarchar1024),
		registrationErr,
	)
}

func (o *OAuthClient) Compare(other *OAuthClient) int {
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
	if c := CompareNullString(o.TokenEndpointAuthMethod, other.TokenEndpointAuthMethod); c != 0 {
		return c
	}
	return CompareNullStringArray(o.Scopes, other.Scopes)
}

func (o *OAuthClient) Equal(other *OAuthClient) bool {
	return o == nil && other == nil || o != nil && other != nil && o.Compare(other) == 0
}
