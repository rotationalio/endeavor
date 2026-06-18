package mock

import (
	"context"
	"database/sql"

	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/x/dsn"
)

func Open(uri *dsn.DSN) (*Store, error) {
	return &Store{}, nil
}

type Store struct{}

func (s *Store) Close() error {
	return nil
}

func (s *Store) SQLDB() *sql.DB {
	return nil
}

func (s *Store) Provider() string {
	return dsn.Mock
}

func (s *Store) BeginTx(ctx context.Context, opts *sql.TxOptions) (conn.Tx, error) {
	return nil, nil
}

func (s *Store) BeginReadTx(ctx context.Context) (conn.Tx, error) {
	return nil, nil
}

func (s *Store) WithTx(ctx context.Context, opts *sql.TxOptions, fn func(conn.Tx) error) error {
	return nil
}

func (s *Store) WithReadTx(ctx context.Context, fn func(conn.Tx) error) error {
	return nil
}
