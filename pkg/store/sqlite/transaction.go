package sqlite

import (
	"context"
	"database/sql"

	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Transaction implements the store.Tx interface with a SQLite backend.
type Transaction struct {
	tx *sql.Tx
}

// Start a new Transaction with the given context and options.
func (s *Store) BeginTx(ctx context.Context, opts *sql.TxOptions) (transaction *Transaction, err error) {
	// Ensure the options respect the read-only option specified by the user.
	if opts == nil {
		opts = &sql.TxOptions{ReadOnly: s.readonly}
	} else if s.readonly && !opts.ReadOnly {
		return nil, errors.ErrReadOnly
	}

	// Create a transaction with the specified context.
	var tx *sql.Tx
	if tx, err = s.conn.BeginTx(ctx, opts); err != nil {
		return nil, err
	}

	return &Transaction{tx: tx}, nil
}

func (t *Transaction) Exec(query string, args ...any) (sql.Result, error) {
	return t.tx.Exec(query, args...)
}

// Commit the transaction.
func (t *Transaction) Commit() error {
	return t.tx.Commit()
}

// Rollback the transaction.
func (t *Transaction) Rollback() error {
	return t.tx.Rollback()
}

func (t *Transaction) Close() error {
	t.tx = nil
	return nil
}

func (t *Transaction) ListExperiments(ctx context.Context) (experiments []*models.Experiment, err error) {
	return listExperiments(t.tx)
}

func (t *Transaction) GetExperiment(ctx context.Context, id ulid.ULID) (*models.Experiment, error) {
	return nil, nil
}

func (t *Transaction) CreateExperiment(ctx context.Context, experiment *models.Experiment) error {
	return nil
}

func (t *Transaction) UpdateExperiment(ctx context.Context, experiment *models.Experiment) error {
	return nil
}

func (t *Transaction) DeleteExperiment(ctx context.Context, id ulid.ULID) error {
	return nil
}
