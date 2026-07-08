package postgres

import (
	"context"
	"database/sql"
	stderrors "errors"
	"time"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/vero"
)

//===========================================================================
// Tx methods
//===========================================================================

const (
	createGrantSQL    = `INSERT INTO grants_v1 (id, kind, resource_id, signed_token, expires_at, max_uses, use_count, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	lockGrantSQL      = `SELECT id, kind, resource_id, signed_token, expires_at, max_uses, use_count, created, modified FROM grants_v1 WHERE id=$1 FOR UPDATE`
	deleteGrantSQL    = `DELETE FROM grants_v1 WHERE id=$1`
	updateGrantUseSQL = `UPDATE grants_v1 SET use_count=$1, modified=$2 WHERE id=$3`
)

// CreateGrant inserts one grants row. The grant id must match the id embedded
// in the issued Vero verification token.
func (t *Tx) CreateGrant(in *models.Grant) (err error) {
	_, spanEnd := t.Span("createGrant",
		attrs.ULID(resource.Grant, in.ID),
		attrs.ULID(resource.Grant, in.ResourceID),
	)
	defer func() { spanEnd("created grant", err) }()

	// Require a non-zero id (matches the Vero record id).
	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	// Stamp created/modified via [models.Grant.Prepare].
	if _, err = in.Prepare(); err != nil {
		return err
	}

	// INSERT full row from [models.Grant.Params].
	if _, err = t.Exec(createGrantSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

// RedeemGrant validates the raw URL token, locks the matching row, and either
// deletes the grant after its last allowed use or increments use_count.
func (t *Tx) RedeemGrant(rawToken string) (out *models.Redemption, err error) {
	span, spanEnd := t.Span("redeemGrant")
	defer func() { spanEnd("redeemed grant", err) }()

	// Parse the public verification token and recover the grant row id.
	vtok, perr := vero.Parse(rawToken)
	if perr != nil {
		teltrace.RecordMaskedFailure(t.ctx, "grant.redeem.masked", "vero.parse", perr)
		return nil, errors.ErrGrantTokenInvalid
	}

	var grantID ulid.ULID
	if err = grantID.UnmarshalBinary(vtok.RecordID()); err != nil {
		teltrace.RecordMaskedFailure(t.ctx, "grant.redeem.masked", "grant_id.unmarshal", err)
		return nil, errors.ErrGrantTokenInvalid
	}
	span.SetAttributes(attrs.ULID(resource.Grant, grantID))

	// Lock the row so concurrent redeemers serialize on use_count.
	row := &models.Grant{}
	if err = row.Scan(t.QueryRow(lockGrantSQL, grantID)); err != nil {
		if stderrors.Is(err, sql.ErrNoRows) {
			teltrace.RecordMaskedFailure(t.ctx, "grant.redeem.masked", "grant.row_missing", err)
			return nil, errors.ErrGrantNotFound
		}
		return nil, dbe(err)
	}
	span.SetAttributes(attrs.String("grant.resource", row.ResourceID.String()))

	// Reconstruct signed server state and verify it against the client token.
	var signed vero.SignedToken
	if err = signed.UnmarshalBinary(row.SignedToken); err != nil {
		teltrace.RecordMaskedFailure(t.ctx, "grant.redeem.masked", "signed_token.unmarshal", err)
		return nil, errors.ErrGrantTokenInvalid
	}

	ok, verr := signed.Verify(vtok)
	if verr != nil || !ok {
		if verr != nil {
			teltrace.RecordMaskedFailure(t.ctx, "grant.redeem.masked", "vero.verify", verr)
		} else {
			teltrace.RecordMaskedFailure(t.ctx, "grant.redeem.masked", "vero.verify", stderrors.New("verification returned false"))
		}
		return nil, errors.ErrGrantTokenInvalid
	}

	// Enforce expiry from both Vero material and the persisted column.
	if signed.Token.IsExpired() || time.Now().After(row.ExpiresAt) {
		return nil, errors.ErrGrantExpired
	}

	if row.UseCount >= row.MaxUses {
		return nil, errors.ErrGrantExhausted
	}

	// Consume one use: delete on last use, otherwise bump use_count.
	newCount := row.UseCount + 1
	now := time.Now().UTC()

	if newCount >= row.MaxUses {
		if _, err = t.Exec(deleteGrantSQL, grantID); err != nil {
			return nil, dbe(err)
		}
		teltrace.AddSpanEvent(t.ctx, "deleted grant")
	} else {
		if _, err = t.Exec(updateGrantUseSQL, newCount, now, grantID); err != nil {
			return nil, dbe(err)
		}
		teltrace.AddSpanEvent(t.ctx, "updated grant use count")
	}

	span.SetAttributes(
		attrs.Int("grant.use_count", newCount),
		attrs.Int("grant.max_uses", row.MaxUses),
	)

	return &models.Redemption{
		GrantID:    row.ID,
		GrantKind:  row.GrantKind,
		ResourceID: row.ResourceID,
		UseCount:   newCount,
		MaxUses:    row.MaxUses,
	}, nil
}

//===========================================================================
// Store methods
//===========================================================================

// CreateGrant persists a new grant in its own write transaction and commits on success.
func (s *Store) CreateGrant(ctx context.Context, in *models.Grant) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateGrant(in); err != nil {
		return err
	}

	return tx.Commit()
}

// RedeemGrant runs token verification and use accounting in one transaction so
// concurrent redeemers cannot exceed max_uses.
func (s *Store) RedeemGrant(ctx context.Context, rawToken string) (out *models.Redemption, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RedeemGrant(rawToken); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}
