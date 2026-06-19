package store

import (
	"database/sql"
	"io"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// ErrMapper maps backend errors to Endeavor domain errors.
type ErrMapper func(error) error

// Used to connect to a database backend such as Postgres or SQLite.
type Backend interface {
	io.Closer
	conn.Beginner
}

//============================================================================
// Store interfaces are specifically associated with Backend implementations
// and are not used by outside callers. Callers use [Store] and [Txn] directly.
//============================================================================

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
