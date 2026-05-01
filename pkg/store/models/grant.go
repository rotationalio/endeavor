package models

import (
	stderrors "errors"
	"fmt"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/vero"
)

//===========================================================================
// Row and redemption types
//===========================================================================

// Grant is one persisted Vero-backed grant row (see the grants table migration).
// The URL carries only the verification token; SignedToken holds server state.
//
// Use [NewGrant] to mint a row and public token; [Grant.Vero] builds token material
// for an existing grant id and expiry.
type Grant struct {
	BaseModel
	// GrantKind selects how ResourceID is interpreted.
	GrantKind enum.GrantKind
	// ResourceID is the opaque capability target for this GrantKind.
	ResourceID ulid.ULID
	// SignedToken is the serialized Vero signed payload verified at redeem time.
	SignedToken []byte
	// ExpiresAt is wall-clock expiry enforced alongside the Vero payload.
	ExpiresAt time.Time
	// MaxUses caps successful redeems before the row is removed or rejected.
	MaxUses int
	// UseCount counts completed redeems so far.
	UseCount int
}

// NewGrant returns a new [Grant] row and public verification token that expires after
// ttl. ttl must be greater than zero.
func NewGrant(grantKind enum.GrantKind, resourceID ulid.ULID, ttl time.Duration, maxUses int) (grant *Grant, publicToken string, err error) {
	if ttl <= 0 {
		return nil, "", fmt.Errorf("models: %w", errors.ErrGrantInvalidTTL)
	}

	if maxUses < 1 {
		maxUses = 1
	}

	grantID := ulid.MakeSecure()
	expires := time.Now().UTC().Add(ttl)

	grant = &Grant{
		BaseModel:  BaseModel{ID: grantID},
		GrantKind:  grantKind,
		ResourceID: resourceID,
		ExpiresAt:  expires,
		MaxUses:    maxUses,
		UseCount:   0,
	}

	vt, stok, err := grant.Vero(expires)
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

// Redemption is returned after a grant row is locked, verified, and its use
// counter advanced (or the row deleted on the final use).
type Redemption struct {
	// GrantID is the primary key of the grants row that was redeemed.
	GrantID ulid.ULID
	// GrantKind is copied from the row for callers that branch on grant type.
	GrantKind enum.GrantKind
	// ResourceID is the target id (e.g. media id for GrantKindMediaServe).
	ResourceID ulid.ULID
	// UseCount is the new counter after this redeem (including this request).
	UseCount int
	// MaxUses is the cap copied from the grant for logging and tracing.
	MaxUses int
}

//===========================================================================
// Model implementation (Grant)
//===========================================================================

var _ Model = (*Grant)(nil)

// Prepare validates timestamps for insert or update. The grant ID must already
// be set (it doubles as the Vero record id) before the first insert. MaxUses is
// the only field normalized here: values below 1 become 1 (every grant allows
// at least one successful redeem). Callers should not duplicate that rule elsewhere.
func (g *Grant) Prepare() (created bool, err error) {
	if g.ID.IsZero() {
		return false, stderrors.Join(errors.ErrMissingID, stderrors.New("grant id must be set before save"))
	}

	if g.MaxUses < 1 {
		g.MaxUses = 1
	}

	// First insert: stamp both timestamps; updates only bump Modified.
	if g.Created.IsZero() {
		now := time.Now().UTC()
		g.Created = now
		g.Modified = now
		return true, nil
	}

	g.Modified = time.Now().UTC()
	return false, nil
}

// Scan reads one grants row from the database.
func (g *Grant) Scan(scanner Scanner) error {
	if err := scanner.Scan(
		&g.ID,
		&g.GrantKind,
		&g.ResourceID,
		&g.SignedToken,
		&g.ExpiresAt,
		&g.MaxUses,
		&g.UseCount,
		&g.Created,
		&g.Modified,
	); err != nil {
		return err
	}
	return nil
}

// Params returns column values for INSERT into grants.
func (g *Grant) Params() []any {
	return []any{
		g.ID,
		g.GrantKind,
		g.ResourceID,
		g.SignedToken,
		g.ExpiresAt,
		g.MaxUses,
		g.UseCount,
		g.Created,
		g.Modified,
	}
}

// UpdateParams satisfies [Model]. Grants are updated only through dedicated
// redeem SQL in the postgres package, so this method is not used at runtime.
func (g *Grant) UpdateParams() []any {
	return []any{
		g.SignedToken,
		g.ExpiresAt,
		g.MaxUses,
		g.UseCount,
		g.Modified,
		g.ID,
	}
}
