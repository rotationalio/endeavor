package sqlite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	clienttype "go.rtnl.ai/endeavor/pkg/horizon/client/type"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

const (
	retrieveIntegrationSQL     = `SELECT id, meta, name, endpoint, auth_type, credentials, protocol_version, capabilities, server_info, instructions, status, last_refresh, usage_id, created, modified FROM integrations WHERE id = :id`
	updateIntegrationStatusSQL = `UPDATE integrations SET status = :status, modified = :modified WHERE id = :id AND status = :expect`
)

// AtomicUpdateIntegrationStatus reads the row, verifies expect, then updates with a
// conditional write (SQLite has no SELECT FOR UPDATE).
func (t *tx) AtomicUpdateIntegrationStatus(id ulid.ULID, expect, next clienttype.Status) error {
	if id.IsZero() {
		return errors.ErrMissingID
	}

	cur := &models.Integration{}
	if err := cur.Scan(tidal.Retrieve, t.QueryRow(retrieveIntegrationSQL, sql.Named("id", id))); err != nil {
		return err
	}
	if cur.Status != expect {
		return errors.ErrCASFailed
	}

	modified := fields.TimeNow()
	result, err := t.Exec(updateIntegrationStatusSQL,
		sql.Named("status", next),
		sql.Named("modified", modified),
		sql.Named("id", id),
		sql.Named("expect", expect),
	)
	if err != nil {
		return err
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrCASFailed
	}
	return nil
}
