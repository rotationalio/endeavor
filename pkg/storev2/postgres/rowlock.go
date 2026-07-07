package postgres

import (
	"database/sql"
	stderrors "errors"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal/conn"
)

const (
	lockCofferKeyRowSQL    = `SELECT 1 FROM coffer_keys WHERE key_id = :key_id FOR UPDATE`
	lockCofferSecretRowSQL = `SELECT 1 FROM coffer_secrets WHERE namespace = :namespace AND id = :id FOR UPDATE`
	lockGrantRowSQL        = `SELECT 1 FROM grants WHERE id = :id FOR UPDATE`
	lockIntegrationRowSQL  = `SELECT 1 FROM integrations WHERE id = :id FOR UPDATE`
)

// WithRowLock acquires backend row locks for scope and keyElements, then runs fn.
func (t *tx) WithRowLock(scope []byte, fn func(conn.Tx) error, keyElements ...sql.NamedArg) error {
	if err := t.lockRow(scope, keyElements...); err != nil {
		return err
	}
	return fn(t)
}

// lockRow acquires one FOR UPDATE lock for scope and named key elements.
func (t *tx) lockRow(scope []byte, keyElements ...sql.NamedArg) (err error) {
	switch string(scope) {
	default:
		return errors.ErrUnimplemented
	case "coffer_keys":
		err = t.QueryRow(lockCofferKeyRowSQL, keyElements...).Scan(new(int))
	case "coffer_secrets":
		err = t.QueryRow(lockCofferSecretRowSQL, keyElements...).Scan(new(int))
	case "grants":
		err = t.QueryRow(lockGrantRowSQL, keyElements...).Scan(new(int))
	case "integrations":
		err = t.QueryRow(lockIntegrationRowSQL, keyElements...).Scan(new(int))
	}
	if stderrors.Is(err, sql.ErrNoRows) {
		// Row lock no-op misses are success.
		return nil
	}
	return err
}
