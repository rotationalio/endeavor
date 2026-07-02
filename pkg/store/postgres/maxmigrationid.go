package postgres

import (
	"context"
	"database/sql"
)

// MaxMigrationID returns the highest applied migration id, or 0 when the table is empty.
// Backup and restore compare this value to the schema_version recorded in archive manifests.
func (s *Store) MaxMigrationID(ctx context.Context) (int, error) {
	var n sql.NullInt64
	if err := s.conn.QueryRowContext(ctx, `SELECT MAX(id) FROM migrations_v1`).Scan(&n); err != nil {
		return 0, err
	}
	if !n.Valid {
		return 0, nil
	}
	return int(n.Int64), nil
}

// MaxMigrationID returns the highest migration id visible in this transaction.
func (t *Tx) MaxMigrationID() (int, error) {
	var n sql.NullInt64
	if err := t.QueryRow(`SELECT MAX(id) FROM migrations_v1`).Scan(&n); err != nil {
		return 0, err
	}
	if !n.Valid {
		return 0, nil
	}
	return int(n.Int64), nil
}
