package store

import (
	"context"
	"database/sql"
	"io"

	"go.rtnl.ai/endeavor/pkg/enum"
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
	BAOStore
	CategoryStore
	EnvironmentStore
	IntegrationStore
	MCPPromptStore
	MCPResourceStore
	MCPToolStore
	MediaStore
	MetricStore
	LicenseStore
	ModelStore
	ProviderStore
	SchemaStore
	UsageStore
	UserStore
}

type AgentStore interface {
	ListAgents(filter.ListFilter) (tidal.Cursor[*models.Agent], error)
	CreateAgent(*models.Agent) (sql.Result, error)
	AgentExists(sql.NamedArg) (ulid.ULID, error)
	RetrieveAgent(sql.NamedArg) (*models.Agent, error)
	UpdateAgent(*models.Agent) error
	DeleteAgent(sql.NamedArg) (sql.Result, error)
}

type BAOStore interface {
	ListBAOs(filter.ListFilter) (tidal.Cursor[*models.BAO], error)
	CreateBAO(*models.BAO) (sql.Result, error)
	RetrieveBAO(ulid.ULID) (*models.BAO, error)
	UpdateBAO(*models.BAO) error
	DeleteBAO(ulid.ULID) (sql.Result, error)
}

type CategoryStore interface {
	ListCategories(filter.ListFilter) (tidal.Cursor[*models.Category], error)
	CreateCategory(*models.Category) (sql.Result, error)
	RetrieveCategory(ulid.ULID) (*models.Category, error)
	UpdateCategory(*models.Category) error
	DeleteCategory(ulid.ULID) (sql.Result, error)
}

type EnvironmentStore interface {
	ListEnvironments(filter.ListFilter) (tidal.Cursor[*models.Environment], error)
	CreateEnvironment(*models.Environment) (sql.Result, error)
	RetrieveEnvironment(ulid.ULID) (*models.Environment, error)
	UpdateEnvironment(*models.Environment) error
	DeleteEnvironment(ulid.ULID) (sql.Result, error)
}

type IntegrationStore interface {
	ListIntegrations(filter.ListFilter) (tidal.Cursor[*models.Integration], error)
	CreateIntegration(*models.Integration) (sql.Result, error)
	RetrieveIntegration(ulid.ULID) (*models.Integration, error)
	UpdateIntegration(*models.Integration) error
	UpdateIntegrationStatus(ulid.ULID, enum.IntegrationStatus) error
	AtomicUpdateIntegrationStatus(ulid.ULID, enum.IntegrationStatus, enum.IntegrationStatus) error
	DeleteIntegration(ulid.ULID) (sql.Result, error)
}

type MCPPromptStore interface {
	ListMCPPrompts(filter.ListFilter) (tidal.Cursor[*models.MCPPrompt], error)
	CreateMCPPrompt(*models.MCPPrompt) (sql.Result, error)
	RetrieveMCPPrompt(ulid.ULID) (*models.MCPPrompt, error)
	UpdateMCPPrompt(*models.MCPPrompt) error
	DeleteMCPPrompt(ulid.ULID) (sql.Result, error)
}

type MCPResourceStore interface {
	ListMCPResources(filter.ListFilter) (tidal.Cursor[*models.MCPResource], error)
	CreateMCPResource(*models.MCPResource) (sql.Result, error)
	RetrieveMCPResource(ulid.ULID) (*models.MCPResource, error)
	UpdateMCPResource(*models.MCPResource) error
	DeleteMCPResource(ulid.ULID) (sql.Result, error)
}

type MCPToolStore interface {
	ListMCPTools(filter.ListFilter) (tidal.Cursor[*models.MCPTool], error)
	CreateMCPTool(*models.MCPTool) (sql.Result, error)
	RetrieveMCPTool(ulid.ULID) (*models.MCPTool, error)
	UpdateMCPTool(*models.MCPTool) error
	DeleteMCPTool(ulid.ULID) (sql.Result, error)
}

type MediaStore interface {
	ListMedia(filter.ListFilter) (tidal.Cursor[*models.Media], error)
	CreateMedia(*models.Media) (sql.Result, error)
	RetrieveMedia(ulid.ULID) (*models.Media, error)
	UpdateMedia(*models.Media) error
	DeleteMedia(ulid.ULID) (sql.Result, error)
}

type MetricStore interface {
	ListMetrics(filter.ListFilter) (tidal.Cursor[*models.Metric], error)
	CreateMetric(*models.Metric) (sql.Result, error)
	RetrieveMetric(ulid.ULID) (*models.Metric, error)
	RetrieveMetricByTaskSlug(ulid.ULID, string) (*models.Metric, error)
	UpdateMetric(*models.Metric) error
	DeleteMetric(ulid.ULID) (sql.Result, error)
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

type UserStore interface {
	ListUsers(filter.ListFilter) (tidal.Cursor[*models.User], error)
	CreateUser(*models.User) (sql.Result, error)
	RetrieveUser(ulid.ULID) (*models.User, error)
	UpdateUser(*models.User) error
	DeleteUser(ulid.ULID) (sql.Result, error)
}
