// Package grants defines kinds of Vero-backed capability grants, row types for
// Postgres, and helpers to mint verification pairs and full grant rows ([MintGrant]).
// Feature packages embed a grant id in the public token and persist the matching
// signed server state in the grants table.
package grants

import (
	stderrors "errors"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Row and redemption types
//===========================================================================

// Grant is one persisted Vero-backed grant row (see the grants table migration).
// The URL carries only the verification token; SignedToken holds server state.
type Grant struct {
	models.BaseModel
	// Kind selects how ResourceID is interpreted (e.g. media primary key).
	Kind Kind
	// ResourceID is the opaque capability target for this Kind (e.g. media id).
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

// Redemption is returned after a grant row is locked, verified, and its use
// counter advanced (or the row deleted on the final use).
type Redemption struct {
	// GrantID is the primary key of the grants row that was redeemed.
	GrantID ulid.ULID
	// Kind is copied from the row for callers that branch on grant type.
	Kind Kind
	// ResourceID is the target id (e.g. media id for KindMediaServe).
	ResourceID ulid.ULID
	// UseCount is the new counter after this redeem (including this request).
	UseCount int
	// MaxUses is the cap copied from the grant for logging and tracing.
	MaxUses int
}

//===========================================================================
// Model implementation (Grant)
//===========================================================================

var _ models.Model = (*Grant)(nil)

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

// Scan reads one grants row from the database. The kind column is SMALLINT in
// Postgres; lib/pq may deliver it as int64, which we cast to [Kind].
func (g *Grant) Scan(scanner models.Scanner) error {
	var kindDB int64
	if err := scanner.Scan(
		&g.ID,
		&kindDB,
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
	g.Kind = Kind(kindDB)
	return nil
}

// Params returns column values for INSERT into grants.
func (g *Grant) Params() []any {
	return []any{
		g.ID,
		int16(g.Kind),
		g.ResourceID,
		g.SignedToken,
		g.ExpiresAt,
		g.MaxUses,
		g.UseCount,
		g.Created,
		g.Modified,
	}
}

// UpdateParams satisfies [models.Model]. Grants are updated only through
// dedicated redeem SQL in the postgres package, so this method is not used at runtime.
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
