package models

import (
	"bytes"
	"database/sql"
	"fmt"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/vero"
)

// Grant is one persisted Vero-backed grant row (see the grants table migration).
// The URL carries only the verification token; SignedToken holds server state.
//
// Use [NewGrant] to mint a row and public token; [Grant.Vero] builds token material
// for an existing grant id and expiry.
type Grant struct {
	tidal.BaseModel
	ResourceType enum.GrantKind   // Selects how ResourceID is interpreted.
	ResourceID   ulid.ULID        // The opaque capability target for this GrantKind.
	SignedToken  []byte           // The serialized Vero signed payload verified at redeem time.
	ExpiresAt    fields.Timestamp // The wall-clock expiry enforced alongside the Vero payload.
	MaxUses      int              // The cap of successful redeems before the row is removed or rejected.
	UseCount     int              // The count of completed redeems so far.
}

var (
	_ tidal.Model    = (*Grant)(nil)
	_ tidal.Preparer = (*Grant)(nil)
)

// NewGrant returns a new [Grant] row and public verification token that expires after
// ttl. ttl must be greater than zero.
func NewGrant(resourceType enum.GrantKind, resourceID ulid.ULID, ttl time.Duration, maxUses int) (grant *Grant, publicToken string, err error) {
	if ttl <= 0 {
		return nil, "", fmt.Errorf("models: %w", errors.ErrGrantInvalidTTL)
	}

	if maxUses < 1 {
		maxUses = 1
	}

	expires := fields.TimeNow().Add(ttl)
	grantID := ulid.MakeSecure()

	grant = &Grant{
		BaseModel:    tidal.BaseModel{ID: grantID},
		ResourceType: resourceType,
		ResourceID:   resourceID,
		ExpiresAt:    expires,
		MaxUses:      maxUses,
		UseCount:     0,
	}

	vt, stok, err := grant.Vero(expires.Time())
	if err != nil {
		return nil, "", err
	}
	publicToken = vt.String()

	signedBytes, err := stok.MarshalBinary()
	if err != nil {
		return nil, "", fmt.Errorf("models: marshal signed token: %w", err)
	}

	grant.SignedToken = signedBytes
	return grant, publicToken, nil
}

// Vero returns the public verification token and signed server token for this grant's
// ID and the given wall-clock expiry.
func (g *Grant) Vero(expires time.Time) (vero.VerificationToken, *vero.SignedToken, error) {
	rawID, err := g.ID.MarshalBinary()
	if err != nil {
		return nil, nil, fmt.Errorf("models: grant id: %w", err)
	}

	tok, err := vero.New(rawID, expires)
	if err != nil {
		return nil, nil, fmt.Errorf("models: vero token: %w", err)
	}

	vt, st, err := tok.Sign()
	if err != nil {
		return nil, nil, fmt.Errorf("models: sign token: %w", err)
	}
	return vt, st, nil
}

//===========================================================================
// Database Methods
//===========================================================================

var grantFields = [9]string{
	"id",
	"resource_type",
	"resource_id",
	"signed_token",
	"expires_at",
	"max_uses",
	"use_count",
	"created",
	"modified",
}

func (g *Grant) Scan(_ tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&g.ID,
		&g.ResourceType,
		&g.ResourceID,
		&g.SignedToken,
		&g.ExpiresAt,
		&g.MaxUses,
		&g.UseCount,
		&g.Created,
		&g.Modified,
	)
}

func (g *Grant) Fields(_ tidal.Operation) []string {
	return grantFields[:]
}

func (g *Grant) Params(op tidal.Operation) []sql.NamedArg {
	switch op {
	case tidal.Update:
		return []sql.NamedArg{
			{Name: "use_count", Value: g.UseCount},
			{Name: "modified", Value: g.Modified},
			{Name: "id", Value: g.ID},
		}
	default:
		return []sql.NamedArg{
			{Name: "id", Value: g.ID},
			{Name: "resource_type", Value: g.ResourceType},
			{Name: "resource_id", Value: g.ResourceID},
			{Name: "signed_token", Value: g.SignedToken},
			{Name: "expires_at", Value: g.ExpiresAt},
			{Name: "max_uses", Value: g.MaxUses},
			{Name: "use_count", Value: g.UseCount},
			{Name: "created", Value: g.Created},
			{Name: "modified", Value: g.Modified},
		}
	}
}

func (g *Grant) Prepare(op tidal.Operation) {
	switch op {
	case tidal.Create:
		if g.ID.IsZero() {
			g.BaseModel.Prepare(op)
		} else if g.Created.IsZero() {
			g.Created = fields.TimeNow()
			g.Modified = g.Created
		}
	case tidal.Update:
		g.BaseModel.Prepare(op)
	}

	// MaxUses is the only field normalized here: values below 1 become 1 (every grant allows
	// at least one successful redeem). Callers should not duplicate that rule elsewhere.
	if op == tidal.Create && g.MaxUses < 1 {
		g.MaxUses = 1
	}
}

//===========================================================================
// Redemptions
//===========================================================================

// Redemption is returned after a grant row is locked, verified, and its use
// counter advanced (or the row deleted on the final use).
type Redemption struct {
	GrantID      ulid.ULID      // The primary key of the grants row that was redeemed.
	ResourceType enum.GrantKind // ResourceType is copied from the row for callers that branch on grant type.
	ResourceID   ulid.ULID      // The target id (e.g. media id for GrantKindMediaServe).
	UseCount     int            // The new counter after this redeem (including this request).
	MaxUses      int            // The cap copied from the grant for logging and tracing.
}

// GrantIDFromToken parses a public verification token and returns the embedded grant id.
func GrantIDFromToken(rawToken string) (ulid.ULID, error) {
	vtok, err := vero.Parse(rawToken)
	if err != nil {
		return ulid.Zero, errors.ErrGrantTokenInvalid
	}

	var grantID ulid.ULID
	if err = grantID.UnmarshalBinary(vtok.RecordID()); err != nil {
		return ulid.Zero, errors.ErrGrantTokenInvalid
	}
	return grantID, nil
}

// Redeem validates rawToken against g and advances the in-memory use counter.
// The second return value is true when the grant row should be deleted (final use).
func (g *Grant) Redeem(rawToken string) (*Redemption, bool, error) {
	vtok, err := vero.Parse(rawToken)
	if err != nil {
		return nil, false, errors.ErrGrantTokenInvalid
	}

	var grantID ulid.ULID
	if err = grantID.UnmarshalBinary(vtok.RecordID()); err != nil {
		return nil, false, errors.ErrGrantTokenInvalid
	}
	if grantID != g.ID {
		return nil, false, errors.ErrGrantNotFound
	}

	var signed vero.SignedToken
	if err = signed.UnmarshalBinary(g.SignedToken); err != nil {
		return nil, false, errors.ErrGrantTokenInvalid
	}

	ok, verr := signed.Verify(vtok)
	if verr != nil || !ok {
		return nil, false, errors.ErrGrantTokenInvalid
	}

	if signed.Token.IsExpired() || fields.TimeNow().After(g.ExpiresAt) {
		return nil, false, errors.ErrGrantExpired
	}

	if g.UseCount >= g.MaxUses {
		return nil, false, errors.ErrGrantExhausted
	}

	newCount := g.UseCount + 1
	g.UseCount = newCount
	g.Prepare(tidal.Update)
	deleteRow := newCount >= g.MaxUses

	return &Redemption{
		GrantID:      g.ID,
		ResourceType: g.ResourceType,
		ResourceID:   g.ResourceID,
		UseCount:     newCount,
		MaxUses:      g.MaxUses,
	}, deleteRow, nil
}

// Compare provides a stable total ordering over all persisted Grant fields.
func (g *Grant) Compare(other *Grant) int {
	if g == nil || other == nil {
		if g == other {
			return 0
		}
		if g == nil {
			return -1
		}
		return 1
	}

	if c := g.BaseModel.Compare(other.BaseModel); c != 0 {
		return c
	}
	switch {
	case g.ResourceType < other.ResourceType:
		return -1
	case g.ResourceType > other.ResourceType:
		return 1
	}
	if c := g.ResourceID.Compare(other.ResourceID); c != 0 {
		return c
	}
	if c := bytes.Compare(g.SignedToken, other.SignedToken); c != 0 {
		return c
	}
	if c := g.ExpiresAt.Compare(other.ExpiresAt); c != 0 {
		return c
	}
	switch {
	case g.MaxUses < other.MaxUses:
		return -1
	case g.MaxUses > other.MaxUses:
		return 1
	}
	switch {
	case g.UseCount < other.UseCount:
		return -1
	case g.UseCount > other.UseCount:
		return 1
	}
	if c := g.Created.Compare(other.Created); c != 0 {
		return c
	}
	return g.Modified.Compare(other.Modified)
}

// Equal reports whether two Grant values are field-for-field identical.
func (g *Grant) Equal(other *Grant) bool {
	if g == nil || other == nil {
		return g == other
	}
	return g.Compare(other) == 0
}

//============================================================================
// Resource
//============================================================================

func (g *Grant) Resource() resource.Resource {
	return resource.Grant
}
