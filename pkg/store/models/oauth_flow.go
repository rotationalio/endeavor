package models

import (
	"bytes"
	"database/sql"
	"strings"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	oauthtypes "go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

// OAuthFlow stores one durable, single-use OAuth authorization flow.
type OAuthFlow struct {
	tidal.BaseModel
	OwnerKind              oauthtypes.OwnerKind
	OwnerID                ulid.ULID
	OIDCClientID           ulid.ULID
	Resource               string
	StateHash              []byte
	CodeVerifierCiphertext []byte
	RedirectURL            string
	AuthorizationURL       string
	Status                 oauthtypes.FlowStatus
	Error                  sql.NullString
	ExpiresAt              time.Time

	// Claim fields syncronize multiple concurrent claim attempts.
	ClaimedAt      sql.NullTime
	ClaimExpiresAt sql.NullTime
}

var (
	_ tidal.Model     = (*OAuthFlow)(nil)
	_ tidal.Preparer  = (*OAuthFlow)(nil)
	_ tidal.Validator = (*OAuthFlow)(nil)
)

var oauthFlowFields = [16]string{
	"id",
	"owner_kind",
	"owner_id",
	"oidc_client_id",
	"resource",
	"state_hash",
	"code_verifier_ciphertext",
	"redirect_url",
	"authorization_url",
	"status",
	"error",
	"expires_at",
	"claimed_at",
	"claim_expires_at",
	"created",
	"modified",
}

func (o *OAuthFlow) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&o.ID,
		&o.OwnerKind,
		&o.OwnerID,
		&o.OIDCClientID,
		&o.Resource,
		&o.StateHash,
		&o.CodeVerifierCiphertext,
		&o.RedirectURL,
		&o.AuthorizationURL,
		&o.Status,
		&o.Error,
		&o.ExpiresAt,
		&o.ClaimedAt,
		&o.ClaimExpiresAt,
		&o.Created,
		&o.Modified,
	)
}

func (o *OAuthFlow) Fields(_ tidal.Operation) []string {
	return oauthFlowFields[:]
}

func (o *OAuthFlow) Params(op tidal.Operation) []sql.NamedArg {
	if op == tidal.Update {
		return []sql.NamedArg{
			{Name: "owner_kind", Value: o.OwnerKind},
			{Name: "owner_id", Value: o.OwnerID},
			{Name: "oidc_client_id", Value: o.OIDCClientID},
			{Name: "resource", Value: o.Resource},
			{Name: "state_hash", Value: o.StateHash},
			{Name: "code_verifier_ciphertext", Value: o.CodeVerifierCiphertext},
			{Name: "redirect_url", Value: o.RedirectURL},
			{Name: "authorization_url", Value: o.AuthorizationURL},
			{Name: "status", Value: o.Status},
			{Name: "error", Value: o.Error},
			{Name: "expires_at", Value: o.ExpiresAt},
			{Name: "claimed_at", Value: o.ClaimedAt},
			{Name: "claim_expires_at", Value: o.ClaimExpiresAt},
			{Name: "modified", Value: o.Modified},
			{Name: "id", Value: o.ID},
		}
	}
	return []sql.NamedArg{
		{Name: "id", Value: o.ID},
		{Name: "owner_kind", Value: o.OwnerKind},
		{Name: "owner_id", Value: o.OwnerID},
		{Name: "oidc_client_id", Value: o.OIDCClientID},
		{Name: "resource", Value: o.Resource},
		{Name: "state_hash", Value: o.StateHash},
		{Name: "code_verifier_ciphertext", Value: o.CodeVerifierCiphertext},
		{Name: "redirect_url", Value: o.RedirectURL},
		{Name: "authorization_url", Value: o.AuthorizationURL},
		{Name: "status", Value: o.Status},
		{Name: "error", Value: o.Error},
		{Name: "expires_at", Value: o.ExpiresAt},
		{Name: "claimed_at", Value: o.ClaimedAt},
		{Name: "claim_expires_at", Value: o.ClaimExpiresAt},
		{Name: "created", Value: o.Created},
		{Name: "modified", Value: o.Modified},
	}
}

func (o *OAuthFlow) Prepare(op tidal.Operation) {
	o.BaseModel.Prepare(op)
	o.Resource = strings.TrimSpace(o.Resource)
}

func (o *OAuthFlow) Validate(op tidal.Operation) error {
	err := o.BaseModel.Validate(op)
	if err != nil {
		return err
	}
	var (
		ownerKindErr error
		statusErr    error
		stateErr     error
		verifierErr  error
	)
	if o.OwnerKind == oauthtypes.OwnerKindUnknown {
		ownerKindErr = errors.ErrNotNull
	}
	if o.Status == oauthtypes.FlowStatusUnknown {
		statusErr = errors.ErrNotNull
	}
	if len(o.StateHash) == 0 {
		stateErr = errors.ErrNotNull
	}
	if len(o.CodeVerifierCiphertext) == 0 {
		verifierErr = errors.ErrNotNull
	}
	return joinValidation(err,
		ownerKindErr,
		requireNotZero(o.OwnerID, errors.ErrMissingID),
		requireNotZero(o.OIDCClientID, errors.ErrDBReference),
		requireNonEmpty(o.Resource),
		requireMaxLength(o.Resource, maxVarchar2000),
		stateErr,
		verifierErr,
		requireNonEmpty(o.RedirectURL),
		requireMaxLength(o.RedirectURL, maxVarchar2000),
		requireNonEmpty(o.AuthorizationURL),
		statusErr,
		requireNotZero(o.ExpiresAt, errors.ErrNotNull),
	)
}

func (o *OAuthFlow) Compare(other *OAuthFlow) int {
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
	if c := o.OIDCClientID.Compare(other.OIDCClientID); c != 0 {
		return c
	}
	if c := strings.Compare(o.Resource, other.Resource); c != 0 {
		return c
	}
	if c := bytes.Compare(o.StateHash, other.StateHash); c != 0 {
		return c
	}
	if c := bytes.Compare(o.CodeVerifierCiphertext, other.CodeVerifierCiphertext); c != 0 {
		return c
	}
	if c := strings.Compare(o.RedirectURL, other.RedirectURL); c != 0 {
		return c
	}
	if c := strings.Compare(o.AuthorizationURL, other.AuthorizationURL); c != 0 {
		return c
	}
	if c := CompareInt64(int64(o.Status), int64(other.Status)); c != 0 {
		return c
	}
	if c := CompareNullString(o.Error, other.Error); c != 0 {
		return c
	}
	if c := o.ExpiresAt.Compare(other.ExpiresAt); c != 0 {
		return c
	}
	if c := CompareNullTime(o.ClaimedAt, other.ClaimedAt); c != 0 {
		return c
	}
	return CompareNullTime(o.ClaimExpiresAt, other.ClaimExpiresAt)
}

func (o *OAuthFlow) Equal(other *OAuthFlow) bool {
	return o == nil && other == nil || o != nil && other != nil && o.Compare(other) == 0
}
