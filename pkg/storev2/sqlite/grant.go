package sqlite

import (
	"database/sql"
	stderrors "errors"

	eerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

const (
	lockGrantSQL   = `SELECT id, resource_type, resource_id, signed_token, expires_at, max_uses, use_count, created, modified FROM grants WHERE id = :id`
	deleteGrantSQL = `DELETE FROM grants WHERE id = :id AND use_count = :use_count`
	updateGrantSQL = `UPDATE grants SET use_count = :use_count, modified = :modified WHERE id = :id AND use_count = :expected_use_count`
)

// RedeemGrant loads the grant row and applies token redemption.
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

	previousUseCount := row.UseCount
	red, delete, err := row.Redeem(rawToken)
	if err != nil {
		return nil, err
	}

	if err = t.persistRedeem(grantID, row, previousUseCount, delete); err != nil {
		return nil, err
	}
	return red, nil
}

func (t *tx) persistRedeem(grantID ulid.ULID, row *models.Grant, previousUseCount int, delete bool) error {
	var (
		result sql.Result
		err    error
	)
	if delete {
		result, err = t.Exec(deleteGrantSQL,
			sql.Named("id", grantID),
			sql.Named("use_count", previousUseCount),
		)
	} else {
		result, err = t.Exec(updateGrantSQL,
			sql.Named("use_count", row.UseCount),
			sql.Named("modified", row.Modified),
			sql.Named("id", grantID),
			sql.Named("expected_use_count", previousUseCount),
		)
	}
	if err != nil {
		return err
	}

	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return eerrors.ErrGrantExhausted
	}
	return nil
}
