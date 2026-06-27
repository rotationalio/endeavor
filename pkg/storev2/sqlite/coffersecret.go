package sqlite

import (
	"bytes"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

const (
	retrieveCofferSecretSQL  = `SELECT id, namespace, ciphertext, key_id, created, modified FROM coffer_secrets WHERE namespace = :namespace AND id = :id`
	updateCofferSecretCASSQL = `UPDATE coffer_secrets SET ciphertext = :ciphertext, key_id = :key_id, modified = :modified WHERE namespace = :namespace AND id = :id AND ciphertext = :expect`
)

// CompareAndSwapCofferSecret reads the row, verifies oldCipher, then updates with a conditional write.
func (t *tx) CompareAndSwapCofferSecret(namespace string, id ulid.ULID, oldCipher, newCipher, newKeyID []byte) error {
	if id.IsZero() {
		return errors.ErrMissingID
	}

	cur := &models.CofferSecret{}
	if err := cur.Scan(tidal.Retrieve, t.QueryRow(retrieveCofferSecretSQL,
		sql.Named("namespace", namespace),
		sql.Named("id", id),
	)); err != nil {
		return err
	}
	if !bytes.Equal(cur.Ciphertext, oldCipher) {
		return errors.ErrCASFailed
	}

	modified := fields.TimeNow()
	result, err := t.Exec(updateCofferSecretCASSQL,
		sql.Named("ciphertext", newCipher),
		sql.Named("key_id", newKeyID),
		sql.Named("modified", modified),
		sql.Named("namespace", namespace),
		sql.Named("id", id),
		sql.Named("expect", oldCipher),
	)
	if err != nil {
		return err
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrCASFailed
	}
	return nil
}
