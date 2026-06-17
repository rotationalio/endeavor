package postgres

import (
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/x/dsn"
)

func Open(uri *dsn.DSN) (*Store, error) {
	return &Store{}, nil
}

type Store struct {
	conn.DB
}

func (s *Store) Close() error {
	return s.DB.Close()
}
