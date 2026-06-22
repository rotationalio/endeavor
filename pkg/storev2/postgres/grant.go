package postgres

import (
	"database/sql"
	stderrors "errors"

	eerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
)

const (
	lockGrantSQL   = `SELECT id, resource_type, resource_id, signed_token, expires_at, max_uses, use_count, created, modified FROM grants WHERE id = :id FOR UPDATE`
	deleteGrantSQL = `DELETE FROM grants WHERE id = :id`
	updateGrantSQL = `UPDATE grants SET use_count = :use_count, modified = :modified WHERE id = :id`
)

// RedeemGrant locks the grant row and applies token redemption.
func (t *tx) RedeemGrant(rawToken string) (*models.Redemption, error) {
	grantID, err := models.GrantIDFromToken(rawToken)
	if err != nil {
		return nil, err
	}

	row := &models.Grant{}
	if err = row.Scan(tidal.Retrieve, t.QueryRow(lockGrantSQL, sql.Named("id", grantID))); err != nil {
		if stderrors.Is(err, sql.ErrNoRows) {
			return nil, eerrors.ErrGrantNotFound
		}
		return nil, err
	}

	red, delete, err := row.Redeem(rawToken)
	if err != nil {
		return nil, err
	}

	if delete {
		_, err = t.Exec(deleteGrantSQL, sql.Named("id", grantID))
	} else {
		_, err = t.Exec(updateGrantSQL,
			sql.Named("use_count", row.UseCount),
			sql.Named("modified", row.Modified),
			sql.Named("id", grantID),
		)
	}
	if err != nil {
		return nil, err
	}
	return red, nil
}
