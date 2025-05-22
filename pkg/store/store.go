package store

import (
	"context"
	"database/sql"
	"fmt"
	"io"

	"github.com/rotationalio/endeavor/pkg/store/dsn"
	"github.com/rotationalio/endeavor/pkg/store/mock"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/store/sqlite"
	"go.rtnl.ai/ulid"
)

// Open a directory storage provider with the specified URI. Database URLs should either
// specify protocol+transport://user:pass@host/dbname?opt1=a&opt2=b for servers or
// protocol:///relative/path/to/file for embedded databases (for absolute paths, specify
// protocol:////absolute/path/to/file).
func Open(databaseURL string) (s Store, err error) {
	var uri *dsn.DSN
	if uri, err = dsn.Parse(databaseURL); err != nil {
		return nil, err
	}

	// TODO: Implement a real database store here like Postgres or SQLite.
	switch uri.Scheme {
	case dsn.Mock:
		return mock.Open(uri)
	default:
		return nil, fmt.Errorf("unhandled database scheme %q", uri.Scheme)
	}
}

// Store is a generic storage interface allowing multiple storage backends such as
// SQLite or Postgres to be used based on the preference of the user.
type Store interface {
	io.Closer
	ExperimentStore
}

// All Store implementations must implement the Store interface
var (
	_ Store = &mock.Store{}
	_ Store = &sqlite.Store{}
)

// ExperimentStore is an interface for storing and retrieving experiments.
type ExperimentStore interface {
	// Create a new experiment in the store.
	CreateExperiment(ctx context.Context, experiment *models.Experiment) error

	// Get an experiment by its ID.
	GetExperiment(ctx context.Context, id ulid.ULID) (*models.Experiment, error)

	// List all experiments in the store.
	ListExperiments(ctx context.Context) ([]*models.Experiment, error)

	// Update an existing experiment in the store.
	UpdateExperiment(ctx context.Context, experiment *models.Experiment) error

	// Delete an experiment by its ID.
	DeleteExperiment(ctx context.Context, id ulid.ULID) error
}

// Tx is a transaction interface which allows for multiple operations to be performed
// inside of a reversible transaction.
type Tx interface {
	Store
	Exec(query string, args ...any) (sql.Result, error)
	Commit() error
	Rollback() error
}

// All Transaction implementations must implement the Tx interface
var (
	_ Tx = &sqlite.Transaction{}
)
