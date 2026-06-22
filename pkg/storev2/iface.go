package store

import (
	"context"
	"database/sql"
	"io"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Used to connect to a database backend such as Postgres or SQLite.
type Backend interface {
	io.Closer
	conn.Beginner
}

// withTxBackend allows a backend to override transactional callback execution.
type withTxBackend interface {
	WithTx(context.Context, *sql.TxOptions, func(conn.Tx) error) error
}

// withReadTxBackend allows a backend to override readonly callback execution.
type withReadTxBackend interface {
	WithReadTx(context.Context, func(conn.Tx) error) error
}

//============================================================================
// Store interfaces are specifically associated with Backend implementations
// and are not used by outside callers. Callers use [Store] and [Txn] directly.
//============================================================================

// CompleteStore is a convenience interface that combines all the model
// interfaces.
//
// TODO: The mock store is tested against the complete store interface; ensure
// that all new model interfaces are added to this interface.
type CompleteStore interface {
	AgentStore
	LicenseStore
	ModelStore
	ProviderStore
	SchemaStore
	UsageStore
}

type AgentStore interface {
	ListAgents(filter.ListFilter) (tidal.Cursor[*models.Agent], error)
	CreateAgent(*models.Agent) (sql.Result, error)
	AgentExists(sql.NamedArg) (ulid.ULID, error)
	RetrieveAgent(sql.NamedArg) (*models.Agent, error)
	UpdateAgent(*models.Agent) error
	DeleteAgent(sql.NamedArg) (sql.Result, error)
}

type LicenseStore interface {
	ListLicenses(filter.ListFilter) (tidal.Cursor[*models.License], error)
	CreateLicense(*models.License) (sql.Result, error)
	RetrieveLicense(ulid.ULID) (*models.License, error)
	UpdateLicense(*models.License) error
	DeleteLicense(ulid.ULID) (sql.Result, error)
}

type ModelStore interface {
	ListModels(filter.ListFilter) (tidal.Cursor[*models.Model], error)
	CreateModel(*models.Model) (sql.Result, error)
	RetrieveModel(ulid.ULID) (*models.Model, error)
	UpdateModel(*models.Model) error
	DeleteModel(ulid.ULID) (sql.Result, error)
}

type ProviderStore interface {
	ListProviders(filter.ListFilter) (tidal.Cursor[*models.Provider], error)
	CreateProvider(*models.Provider) (sql.Result, error)
	RetrieveProvider(ulid.ULID) (*models.Provider, error)
	UpdateProvider(*models.Provider) error
	DeleteProvider(ulid.ULID) (sql.Result, error)
}

type SchemaStore interface {
	ListSchemas(filter.ListFilter) (tidal.Cursor[*models.Schema], error)
	CreateSchema(*models.Schema) (sql.Result, error)
	RetrieveSchema(ulid.ULID) (*models.Schema, error)
	UpdateSchema(*models.Schema) error
	DeleteSchema(ulid.ULID) (sql.Result, error)
}

type UsageStore interface {
	ListUsages(filter.ListFilter) (tidal.Cursor[*models.Usage], error)
	CreateUsage(*models.Usage) (sql.Result, error)
	RetrieveUsage(ulid.ULID) (*models.Usage, error)
	UpdateUsage(*models.Usage) error
	DeleteUsage(ulid.ULID) (sql.Result, error)
}
