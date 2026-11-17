package store

import (
	"context"
	"database/sql"
	"io"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/provider"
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
// NOTE: The mock store is tested against the complete store interface; ensure
// that all new model interfaces are added to this interface.
type CompleteStore interface {
	AgentStore
	AgentTestCaseStore
	BAOStore
	CategoryStore
	CofferKeyStore
	CofferSecretStore
	CommentStore
	EnvironmentStore
	ExperimentStore
	ExperimentToolStore
	ExperimentPromptStore
	ExperimentTestCaseStore
	ExperimentResourceStore
	GenerationStore
	GenerationMediaStore
	GrantStore
	IntegrationStore
	IntegrationCategoryStore
	LicenseStore
	MCPToolStore
	MCPPromptStore
	MCPResourceStore
	MediaStore
	MetricStore
	ModelStore
	ModelRestrictionsStore
	ModelGovernancePolicyStore
	NotificationStore
	ProviderStore
	ProviderCredentialStore
	ReleaseStore
	ReviewStore
	SchemaStore
	ScoreStore
	TaskStore
	TaskTestCaseStore
	TestCaseStore
	TestCaseVersionStore
	TestCaseAttachmentStore
	UsageStore
	UserStore
}

type AgentStore interface {
	ListAgents(filter.ListFilter) (tidal.Cursor[*models.Agent], error)
	CreateAgent(*models.Agent) (sql.Result, error)
	// [sql.NamedArg] Name is "id" ([ulid.ULID]) or "slug" (string).
	AgentExists(sql.NamedArg) (ulid.ULID, error)
	// [sql.NamedArg] Name is "id" ([ulid.ULID]) or "slug" (string).
	RetrieveAgent(sql.NamedArg) (*models.Agent, error)
	UpdateAgent(*models.Agent) error
	// [sql.NamedArg] Name is "id" ([ulid.ULID]) or "slug" (string).
	DeleteAgent(sql.NamedArg) (sql.Result, error)
}

type AgentTestCaseStore interface {
	ListTestCasesForAgent(idOrSlug sql.NamedArg, filter filter.ListFilter) (tidal.Cursor[*models.TestCase], error)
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

type CommentStore interface {
	ListComments(filter.ListFilter) (tidal.Cursor[*models.Comment], error)
	CreateComment(*models.Comment) (sql.Result, error)
	RetrieveComment(ulid.ULID) (*models.Comment, error)
	UpdateComment(*models.Comment) error
	DeleteComment(ulid.ULID) (sql.Result, error)
}

// CofferKeyStoreBackend holds provider-specific coffer key operations.
// Generic [Txn] methods delegate here when the underlying conn.Tx
// is a postgres or sqlite backend wrapper.
type CofferKeyStoreBackend interface {
	// LockCofferTables acquires exclusive locks for coffer retire (CLI).
	// Returns [errors.ErrUnimplemented] if the backend does not implement it.
	LockCofferTables() error
}

type CofferKeyStore interface {
	ListCofferKeys(filter.ListFilter) (tidal.Cursor[*models.CofferKey], error)
	CreateCofferKey(*models.CofferKey) (sql.Result, error)
	RetrieveCofferKey([]byte) (*models.CofferKey, error)
	UpdateCofferKey(*models.CofferKey) error
	// MarkCofferKeyRetired sets keyID retired at retiredAt when the key is live and no secrets reference it.
	MarkCofferKeyRetired(keyID []byte, retiredAt time.Time) error
	CofferKeyStoreBackend
}

// CofferSecretStoreBackend holds provider-specific coffer secret operations.
// Generic [Txn] methods delegate here when the underlying conn.Tx
// is a postgres or sqlite backend wrapper.
type CofferSecretStoreBackend interface {
	// CompareAndSwapCofferSecret replaces newCipher when the stored ciphertext equals oldCipher.
	// Returns [errors.ErrUnimplemented] if the backend does not implement it.
	CompareAndSwapCofferSecret(namespace string, id ulid.ULID, oldCipher, newCipher, newKeyID []byte) error
}

type CofferSecretStore interface {
	ListCofferSecrets(filter.ListFilter) (tidal.Cursor[*models.CofferSecret], error)
	CreateCofferSecret(*models.CofferSecret) (sql.Result, error)
	RetrieveCofferSecret(string, ulid.ULID) (*models.CofferSecret, error)
	UpdateCofferSecret(*models.CofferSecret) error
	DeleteCofferSecret(string, ulid.ULID) (sql.Result, error)
	// CountCofferSecrets counts rows matching filter. ORDER BY, LIMIT, and OFFSET are ignored.
	CountCofferSecrets(filter filter.ListFilter) (int64, error)
	CofferSecretStoreBackend
}

type EnvironmentStore interface {
	EnsureEnvironment() error
	ListEnvironments(filter.ListFilter) (tidal.Cursor[*models.Environment], error)
	ListModelEnvironments(ulid.ULID) (tidal.Cursor[*models.Environment], error)
	CreateEnvironment(*models.Environment) (sql.Result, error)
	// [sql.NamedArg] Name is "id" ([ulid.ULID]) or "slug" (string).
	EnvironmentExists(sql.NamedArg) (ulid.ULID, error)
	SetDefaultEnvironment(sql.NamedArg) error
	RetrieveDefaultEnvironment() (*models.Environment, error)
	// [sql.NamedArg] Name is "id" ([ulid.ULID]) or "slug" (string).
	RetrieveEnvironment(sql.NamedArg) (*models.Environment, error)
	UpdateEnvironment(*models.Environment) error
	DeleteEnvironment(sql.NamedArg) (sql.Result, error)
}

type ExperimentPromptStore interface {
	ListExperimentPrompts(filter.ListFilter) (tidal.Cursor[*models.ExperimentPrompt], error)
	CreateExperimentPrompt(*models.ExperimentPrompt) (sql.Result, error)
	RetrieveExperimentPrompt(experimentID, promptID ulid.ULID) (*models.ExperimentPrompt, error)
	DeleteExperimentPrompt(experimentID, promptID ulid.ULID) (sql.Result, error)
}

type ExperimentResourceStore interface {
	ListExperimentResources(filter.ListFilter) (tidal.Cursor[*models.ExperimentResource], error)
	CreateExperimentResource(*models.ExperimentResource) (sql.Result, error)
	RetrieveExperimentResource(experimentID, resourceID ulid.ULID) (*models.ExperimentResource, error)
	DeleteExperimentResource(experimentID, resourceID ulid.ULID) (sql.Result, error)
}

type ExperimentStore interface {
	ListExperiments(filter.ListFilter) (tidal.Cursor[*models.Experiment], error)
	CreateExperiment(*models.Experiment) (sql.Result, error)
	CreateExperiments([]*models.Experiment) error
	// [sql.NamedArg] Name is "id" ([ulid.ULID]) or "slug" (string).
	ExperimentExists(sql.NamedArg) (ulid.ULID, error)
	// [sql.NamedArg] Name is "id" ([ulid.ULID]) or "slug" (string).
	RetrieveExperiment(sql.NamedArg) (*models.Experiment, error)
	UpdateExperiment(*models.Experiment) error
	// [sql.NamedArg] Name is "id" ([ulid.ULID]) or "slug" (string).
	DeleteExperiment(sql.NamedArg) (sql.Result, error)
	UpdateExperimentStatus(ulid.ULID) error
	ExperimentReady(ulid.ULID) error
	LoadExperimentCapabilities(*models.Experiment) error
}

type ExperimentTestCaseStore interface {
	ListTestCasesForExperiment(idOrSlug sql.NamedArg, filter filter.ListFilter) (tidal.Cursor[*models.TestCase], error)
	ListExperimentTestCases(filter.ListFilter) (tidal.Cursor[*models.ExperimentTestCase], error)
	CreateExperimentTestCase(*models.ExperimentTestCase) (sql.Result, error)
	RetrieveExperimentTestCase(experimentID, testCaseVersionID ulid.ULID) (*models.ExperimentTestCase, error)
	UpdateExperimentTestCase(*models.ExperimentTestCase) error
	DeleteExperimentTestCase(experimentID, testCaseVersionID ulid.ULID) (sql.Result, error)
}

type ExperimentToolStore interface {
	ListExperimentTools(filter.ListFilter) (tidal.Cursor[*models.ExperimentTool], error)
	CreateExperimentTool(*models.ExperimentTool) (sql.Result, error)
	RetrieveExperimentTool(experimentID, toolID ulid.ULID) (*models.ExperimentTool, error)
	DeleteExperimentTool(experimentID, toolID ulid.ULID) (sql.Result, error)
}

type GenerationStore interface {
	ListGenerations(filter.ListFilter) (tidal.Cursor[*models.Generation], error)
	ListGenerationsForRelease(releaseID ulid.ULID, filter *filter.Filter) (tidal.Cursor[*models.Generation], error)
	CreateGeneration(*models.Generation) (sql.Result, error)
	RetrieveGeneration(ulid.ULID) (*models.Generation, error)
	RetrievePrevNextGenerations(generation *models.Generation) (prev *models.Generation, next *models.Generation, err error)
	UpdateGeneration(*models.Generation) error
	DeleteGeneration(ulid.ULID) (sql.Result, error)
}

type GenerationMediaStore interface {
	ListGenerationMedia(filter.ListFilter) (tidal.Cursor[*models.GenerationMedia], error)
	CreateGenerationMedia(*models.GenerationMedia) (sql.Result, error)
	RetrieveGenerationMedia(generationID, mediaID ulid.ULID) (*models.GenerationMedia, error)
	DeleteGenerationMedia(generationID, mediaID ulid.ULID) (sql.Result, error)
}

// GrantStoreBackend holds provider-specific grant operations.
// Generic [Txn] methods delegate here when the underlying conn.Tx
// is a postgres or sqlite backend wrapper.
type GrantStoreBackend interface {
	// RedeemGrant validates rawToken, locks the matching row, and either deletes the grant
	// after its last allowed use or increments use_count.
	// Returns [errors.ErrUnimplemented] if the backend does not implement it.
	RedeemGrant(rawToken string) (*models.Redemption, error)
}

type GrantStore interface {
	ListGrants(filter.ListFilter) (tidal.Cursor[*models.Grant], error)
	CreateGrant(*models.Grant) (sql.Result, error)
	RetrieveGrant(ulid.ULID) (*models.Grant, error)
	UpdateGrant(*models.Grant) error
	DeleteGrant(ulid.ULID) (sql.Result, error)
	GrantStoreBackend
}

type IntegrationCategoryStore interface {
	ListIntegrationCategories(filter.ListFilter) (tidal.Cursor[*models.IntegrationCategory], error)
	CreateIntegrationCategory(*models.IntegrationCategory) (sql.Result, error)
	RetrieveIntegrationCategory(integrationID, categoryID ulid.ULID) (*models.IntegrationCategory, error)
	DeleteIntegrationCategory(integrationID, categoryID ulid.ULID) (sql.Result, error)
}

// IntegrationStoreBackend holds provider-specific integration operations.
// Generic [Txn] methods delegate here when the underlying conn.Tx
// is a postgres or sqlite backend wrapper.
type IntegrationStoreBackend interface {
	// AtomicUpdateIntegrationStatus sets next only when the current status equals expect.
	// Returns [errors.ErrUnimplemented] if the backend does not implement it.
	AtomicUpdateIntegrationStatus(id ulid.ULID, expect, next provider.Status) error
}

type IntegrationStore interface {
	ListIntegrations(filter.ListFilter) (tidal.Cursor[*models.Integration], error)
	CreateIntegration(*models.Integration) (sql.Result, error)
	RetrieveIntegration(ulid.ULID) (*models.Integration, error)
	UpdateIntegration(*models.Integration) error
	// UpdateIntegrationStatus sets status and the modified timestamp for id.
	UpdateIntegrationStatus(id ulid.ULID, status provider.Status) error
	DeleteIntegration(ulid.ULID) (sql.Result, error)
	IntegrationStoreBackend
}

type LicenseStore interface {
	ListLicenses(filter.ListFilter) (tidal.Cursor[*models.License], error)
	CreateLicense(*models.License) (sql.Result, error)
	RetrieveLicense(sql.NamedArg) (*models.License, error)
	UpdateLicense(*models.License) error
	DeleteLicense(sql.NamedArg) (sql.Result, error)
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
	RetrieveMediaByURI(uri string) (*models.Media, error)
	CountMediaByChecksum([]byte) (int64, error)
	UpdateMedia(*models.Media) error
	DeleteMedia(ulid.ULID) (sql.Result, error)
	MediaStoreBackend
}

type MediaStoreBackend interface {
	SearchMedia(query string, filter filter.ListFilter) (tidal.Cursor[*models.Media], error)
}

type MetricStore interface {
	ListMetrics(filter.ListFilter) (tidal.Cursor[*models.Metric], error)
	ListMetricsForTask(taskIDorSlug any, filter *filter.Filter) (tidal.Cursor[*models.Metric], error)
	ListSystemMetricsForTask(taskIDorSlug any, filter *filter.Filter) ([]int16, error)
	CreateMetric(*models.Metric) (sql.Result, error)
	// [sql.NamedArg] Name is "id" ([ulid.ULID]) or "slug" (string).
	RetrieveMetric(sql.NamedArg) (*models.Metric, error)
	UpdateMetric(*models.Metric) error
	// [sql.NamedArg] Name is "id" ([ulid.ULID]) or "slug" (string).
	DeleteMetric(sql.NamedArg) (sql.Result, error)
}

type ModelStore interface {
	ModelExistsByName(name string, providerID *ulid.ULID) (ulid.ULID, error)
	ListModels(filter.ListFilter) (tidal.Cursor[*models.Model], error)
	CreateModel(*models.Model) (sql.Result, error)
	RetrieveModel(sql.NamedArg) (*models.Model, error)
	UpdateModel(*models.Model) error
	DeleteModel(sql.NamedArg) (sql.Result, error)
}

type ModelGovernancePolicyStore interface {
	ListModelGovernancePolicies(filter.ListFilter) (tidal.Cursor[*models.ModelGovernancePolicy], error)
	CreateModelGovernancePolicy(*models.ModelGovernancePolicy) (sql.Result, error)
	RetrieveModelGovernancePolicy(ulid.ULID) (*models.ModelGovernancePolicy, error)
	UpdateModelGovernancePolicy(*models.ModelGovernancePolicy) error
	DeleteModelGovernancePolicy(ulid.ULID) (sql.Result, error)
}

type ModelRestrictionsStore interface {
	ListModelRestrictions(modelID ulid.ULID) (tidal.Cursor[*models.ModelGovernancePolicy], error)
	RestrictModel(modelID, policyID ulid.ULID) error
	DeleteModelRestriction(modelID, policyID ulid.ULID) error
}

type NotificationStore interface {
	ListNotifications(filter.ListFilter) (tidal.Cursor[*models.Notification], error)
	MarkAllNotifications(recipientID ulid.ULID, isRead bool) (sql.Result, error)
	CreateNotification(*models.Notification) (sql.Result, error)
	RetrieveNotification(ulid.ULID) (*models.Notification, error)
	UpdateNotification(*models.Notification) error
	DeleteNotification(ulid.ULID) (sql.Result, error)
}

type ProviderStore interface {
	ListProviders(filter.ListFilter) (tidal.Cursor[*models.Provider], error)
	CreateProvider(*models.Provider) (sql.Result, error)
	RetrieveProvider(sql.NamedArg) (*models.Provider, error)
	UpdateProvider(*models.Provider) error
	UpdateProviderStatus(sql.NamedArg, provider.Status) error
	UpdateProviderCatalogCached(sql.NamedArg, time.Time) error
	DeleteProvider(sql.NamedArg) (sql.Result, error)
	ProviderExists(sql.NamedArg) (ulid.ULID, error)
	SetDefaultProvider(any) error
	RetrieveDefaultProvider() (*models.Provider, error)
}

type ProviderCredentialStore interface {
	ListProviderCredentials(filter.ListFilter) (tidal.Cursor[*models.ProviderCredential], error)
	CreateProviderCredential(*models.ProviderCredential) (sql.Result, error)
	RetrieveProviderCredential(providerID, secretID ulid.ULID) (*models.ProviderCredential, error)
	UpdateProviderCredential(*models.ProviderCredential) error
	UpdateProviderCredentialLastUsed(providerID, secretID ulid.ULID, lastUsed time.Time) error
	UpdateProviderCredentialStatus(providerID, secretID ulid.ULID, status provider.Status) error
	SetDefaultProviderCredential(providerID, secretID ulid.ULID) error
	RetrieveDefaultProviderCredential(providerID ulid.ULID) (*models.ProviderCredential, error)
	DeleteProviderCredential(providerID, secretID ulid.ULID) (sql.Result, error)
}

type ReviewStore interface {
	ListReviews(filter.ListFilter) (tidal.Cursor[*models.Review], error)
	CreateReview(*models.Review) (sql.Result, error)
	RetrieveReview(ulid.ULID) (*models.Review, error)
	UpdateReview(*models.Review) error
	DeleteReview(ulid.ULID) (sql.Result, error)
}

type SchemaStore interface {
	ListSchemas(filter.ListFilter) (tidal.Cursor[*models.Schema], error)
	CreateSchema(*models.Schema) (sql.Result, error)
	RetrieveSchema(sql.NamedArg) (*models.Schema, error)
	UpdateSchema(*models.Schema) error
	DeleteSchema(sql.NamedArg) (sql.Result, error)
}

type ScoreStoreBackend interface {
	ListScoreSummaries(metricID ulid.ULID) (summaries []*models.ScoreSummary, err error)
}

type ScoreStore interface {
	ListScores(filter.ListFilter) (tidal.Cursor[*models.Score], error)
	CreateScore(*models.Score) (sql.Result, error)
	RetrieveScore(reviewerID, generationID, metricID ulid.ULID) (*models.Score, error)
	// UpsertScore creates or updates a score by its composite key.
	UpsertScore(*models.Score) error
	UpdateScore(*models.Score) error
	DeleteScore(reviewerID, generationID, metricID ulid.ULID) (sql.Result, error)
	ScoreStoreBackend
}

type ReleaseStore interface {
	ListReleases(filter filter.ListFilter) (tidal.Cursor[*models.Release], error)
	ListReleasesForTask(taskIDorSlug sql.NamedArg, filter *filter.Filter) (tidal.Cursor[*models.Release], error)
	// CreateRelease promotes a Release from its Experiment and
	// snapshots the Experiment's prompts, resources, tools, and derived
	// integrations.
	CreateRelease(release *models.Release) error
	RetrieveRelease(id ulid.ULID) (*models.Release, error)
	UpdateRelease(release *models.Release) error
	DeleteRelease(id ulid.ULID) (sql.Result, error)
	// LatestRelease returns the highest semantic-versioned Release for the
	// task and environment that is deployed and not retired.
	LatestRelease(taskULIDorSlug sql.NamedArg, environmentID ulid.ULID) (*models.Release, error)
	// CloneRelease creates a new Release in the destination environment
	// identified by environmentID. It copies the source Release metadata and
	// immutable capability and integration snapshots, while resetting the new
	// Release's ID, provider, usage, deployed, and retired state.
	CloneRelease(source *models.Release, environmentID ulid.ULID) (*models.Release, error)
}

type TaskStore interface {
	ListTasks(filter.ListFilter) (tidal.Cursor[*models.Task], error)
	CreateTask(*models.Task) (sql.Result, error)
	// [sql.NamedArg] Name is "id" ([ulid.ULID]) or "slug" (string).
	TaskExists(sql.NamedArg) (ulid.ULID, error)
	// [sql.NamedArg] Name is "id" ([ulid.ULID]) or "slug" (string).
	RetrieveTask(sql.NamedArg) (*models.Task, error)
	UpdateTask(*models.Task) error
	// [sql.NamedArg] Name is "id" ([ulid.ULID]) or "slug" (string).
	DeleteTask(sql.NamedArg) (sql.Result, error)
	VerifyAndUpdateTaskState(ulid.ULID) error

	// NextExperimentName generates a default name for a new experiment.
	NextExperimentName(sql.NamedArg) (string, error)
}

type TaskTestCaseStore interface {
	ListTestCasesForTask(idOrSlug sql.NamedArg, filter filter.ListFilter) (tidal.Cursor[*models.TestCase], error)
	ListTaskTestCases(filter.ListFilter) (tidal.Cursor[*models.TaskTestCase], error)
	CreateTaskTestCase(*models.TaskTestCase) (sql.Result, error)
	RetrieveTaskTestCase(taskID, testCaseID ulid.ULID) (*models.TaskTestCase, error)
	DeleteTaskTestCase(taskID, testCaseID ulid.ULID) (sql.Result, error)
}

type TestCaseAttachmentStore interface {
	ListTestCaseAttachments(filter.ListFilter) (tidal.Cursor[*models.TestCaseAttachment], error)
	CreateTestCaseAttachment(*models.TestCaseAttachment) (sql.Result, error)
	RetrieveTestCaseAttachment(testCaseVersionID, mediaID ulid.ULID) (*models.TestCaseAttachment, error)
	DeleteTestCaseAttachment(testCaseVersionID, mediaID ulid.ULID) (sql.Result, error)
}

type TestCaseStore interface {
	ListTestCases(filter.ListFilter) (tidal.Cursor[*models.TestCase], error)
	CreateTestCase(*models.TestCase) (sql.Result, error)
	RetrieveTestCase(ulid.ULID) (*models.TestCase, error)
	UpdateTestCase(*models.TestCase) error
	DeleteTestCase(ulid.ULID) (sql.Result, error)
	CreateCompassTestCase(taskID ulid.ULID, testCase *models.TestCase, testCaseVersion *models.TestCaseVersion) error
	PopulateTestCaseVersions(testCases []*models.TestCase) error
}

type TestCaseVersionStore interface {
	ListTestCaseVersions(filter.ListFilter) (tidal.Cursor[*models.TestCaseVersion], error)
	CreateTestCaseVersion(*models.TestCaseVersion) (sql.Result, error)
	RetrieveLatestTestCaseVersion(ulid.ULID) (*models.TestCaseVersion, error)
	RetrieveVersionForTestCase(ulid.ULID, int) (*models.TestCaseVersion, error)
	RetrieveTestCaseVersion(ulid.ULID) (*models.TestCaseVersion, error)
	UpdateTestCaseVersion(*models.TestCaseVersion) error
	DeleteTestCaseVersion(ulid.ULID) (sql.Result, error)
}

// UsageStoreBackend holds usage operations which may require locking a row or
// the whole usages table. Update/Delete must be included for the row locking
// to be correct.
type UsageStoreBackend interface {
	// AggregateUsages merges the delta into each usage identified by usageIDs.
	AggregateUsages(delta *models.Usage, usageIDs []ulid.ULID) error
	// Records the tool usage for the integration's usage statistics.
	RecordToolUsage(integrationID ulid.ULID, toolUsage *models.Usage) error
	UpdateUsage(*models.Usage) error
	DeleteUsage(ulid.ULID) (sql.Result, error)
}

type UsageStore interface {
	ListUsages(filter.ListFilter) (tidal.Cursor[*models.Usage], error)
	CreateUsage(*models.Usage) (sql.Result, error)
	UpsertUsage(*models.Usage) (sql.Result, error)
	RetrieveUsage(ulid.ULID) (*models.Usage, error)
	// Records a generation's usage statistics for the generation's parent tree. This
	// includes: experiment usage, task usage, release usage, agent usage, and
	// global usage. If the generation has no task or experiment associated with it,
	// then the usage will be recorded only as global usage. If the provider and/or
	// model IDs or slugs are given, then the associated usages will be updated as
	// well.
	RecordUsage(generation *models.Generation, provider, model string) error
	UsageStoreBackend
}

type UserStore interface {
	ListUsers(filter.ListFilter) (tidal.Cursor[*models.User], error)
	CreateUser(*models.User) (sql.Result, error)
	// Creates a user as-is, with no prep or validation.
	CreateUserAsIs(*models.User) (sql.Result, error)
	RetrieveUser(sql.NamedArg) (*models.User, error)
	UpdateUser(*models.User) error
	DeleteUser(sql.NamedArg) (sql.Result, error)
}
