package postgres

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	eerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/errors"
	"go.rtnl.ai/ulid"
)

const (
	retrieveIntegrationForUpdateSQL = `SELECT id, meta, name, endpoint, auth_type, credentials, protocol_version, capabilities, server_info, instructions, status, last_refresh, usage_id, created, modified FROM integrations WHERE id = :id FOR UPDATE`
	updateIntegrationStatusSQL      = `UPDATE integrations SET status = :status, modified = :modified WHERE id = :id`
)

// AtomicUpdateIntegrationStatus locks the row, verifies expect, then updates to next.
func (t *tx) AtomicUpdateIntegrationStatus(id ulid.ULID, expect, next enum.IntegrationStatus) error {
	if id.IsZero() {
		return eerrors.ErrMissingID
	}

	cur := &models.Integration{}
	if err := cur.Scan(tidal.Retrieve, t.QueryRow(retrieveIntegrationForUpdateSQL, sql.Named("id", id))); err != nil {
		return err
	}
	if cur.Status != expect {
		return eerrors.ErrCASFailed
	}

	modified := time.Now().UTC()
	result, err := t.Exec(updateIntegrationStatusSQL,
		sql.Named("status", next),
		sql.Named("modified", modified),
		sql.Named("id", id),
	)
	if err != nil {
		return err
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}
	return nil
}
