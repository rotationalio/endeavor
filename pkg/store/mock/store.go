// Package mock provides a configurable storev2 backend test double.
//
// Use store.Open("mock:///") in production-path tests. Inside store transaction callbacks,
// call FromTx(tx.Tx) to recover the underlying mock.Store for callback wiring and call assertions.
//
// Use Open directly when you need only the backend and not the store wrapper.
//
// By default, all Store/Tx methods require explicit On* callbacks and panic when missing,
// except lifecycle helpers with safe defaults (Close/Commit/Rollback/WithTx/WithReadTx and
// related begin/provider methods).
//
// Write methods (Create*/Update*/Delete* and [AdditionalReadOnlyWriteMethods]) enforce
// readonly mode and return errors.ErrReadOnly before invoking callbacks.
package mock

import (
	"context"
	"database/sql"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/conn"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/dsn"
)

// Method names for the Store interface.
const (
	Close       = "Close"
	SQLDB       = "SQLDB"
	Provider    = "Provider"
	BeginTx     = "BeginTx"
	BeginReadTx = "BeginReadTx"
	WithTx      = "WithTx"
	WithReadTx  = "WithReadTx"
	Commit      = "Commit"
	Rollback    = "Rollback"
	Query       = "Query"
	QueryRow    = "QueryRow"
	Exec        = "Exec"
)

// Store implements the store.Backend interface with callback functions that tests can
// specify to simulate a specific behavior. The Store is not thread-safe and one mock
// store should be used per test.
type Store struct {
	calls    map[string]int
	readOnly bool

	// Store callbacks
	OnClose       func() error
	OnSQLDB       func() *sql.DB
	OnProvider    func() string
	OnBeginTx     func(context.Context, *sql.TxOptions) (conn.Tx, error)
	OnBeginReadTx func(context.Context) (conn.Tx, error)
	OnWithTx      func(context.Context, *sql.TxOptions, func(conn.Tx) error) error
	OnWithReadTx  func(context.Context, func(conn.Tx) error) error

	// Tx callbacks
	OnCommit   func() error
	OnRollback func() error
	OnQuery    func(string, ...sql.NamedArg) (*sql.Rows, error)
	OnQueryRow func(string, ...sql.NamedArg) *conn.Row
	OnExec     func(string, ...sql.NamedArg) (sql.Result, error)

	// AgentStore callbacks
	OnListAgents    func(filter.ListFilter) (tidal.Cursor[*models.Agent], error)
	OnCreateAgent   func(*models.Agent) (sql.Result, error)
	OnAgentExists   func(sql.NamedArg) (ulid.ULID, error)
	OnRetrieveAgent func(sql.NamedArg) (*models.Agent, error)
	OnUpdateAgent   func(*models.Agent) error
	OnDeleteAgent   func(sql.NamedArg) (sql.Result, error)

	// AgentTestCaseStore callbacks
	OnListTestCasesForAgent func(sql.NamedArg, filter.ListFilter) (tidal.Cursor[*models.TestCase], error)

	// BAOStore callbacks
	OnListBAOs    func(filter.ListFilter) (tidal.Cursor[*models.BAO], error)
	OnCreateBAO   func(*models.BAO) (sql.Result, error)
	OnRetrieveBAO func(ulid.ULID) (*models.BAO, error)
	OnUpdateBAO   func(*models.BAO) error
	OnDeleteBAO   func(ulid.ULID) (sql.Result, error)

	// CategoryStore callbacks
	OnListCategories   func(filter.ListFilter) (tidal.Cursor[*models.Category], error)
	OnCreateCategory   func(*models.Category) (sql.Result, error)
	OnRetrieveCategory func(ulid.ULID) (*models.Category, error)
	OnUpdateCategory   func(*models.Category) error
	OnDeleteCategory   func(ulid.ULID) (sql.Result, error)

	// CommentStore callbacks
	OnListComments    func(filter.ListFilter) (tidal.Cursor[*models.Comment], error)
	OnCreateComment   func(*models.Comment) (sql.Result, error)
	OnRetrieveComment func(ulid.ULID) (*models.Comment, error)
	OnUpdateComment   func(*models.Comment) error
	OnDeleteComment   func(ulid.ULID) (sql.Result, error)

	// CofferKeyStore callbacks
	OnListCofferKeys       func(filter.ListFilter) (tidal.Cursor[*models.CofferKey], error)
	OnCreateCofferKey      func(*models.CofferKey) (sql.Result, error)
	OnRetrieveCofferKey    func([]byte) (*models.CofferKey, error)
	OnUpdateCofferKey      func(*models.CofferKey) error
	OnMarkCofferKeyRetired func([]byte, time.Time) error
	OnLockCofferTables     func() error

	// CofferSecretStore callbacks
	OnListCofferSecrets          func(filter.ListFilter) (tidal.Cursor[*models.CofferSecret], error)
	OnCreateCofferSecret         func(*models.CofferSecret) (sql.Result, error)
	OnRetrieveCofferSecret       func(string, ulid.ULID) (*models.CofferSecret, error)
	OnUpdateCofferSecret         func(*models.CofferSecret) error
	OnDeleteCofferSecret         func(string, ulid.ULID) (sql.Result, error)
	OnCountCofferSecrets         func(filter.ListFilter) (int64, error)
	OnCompareAndSwapCofferSecret func(string, ulid.ULID, []byte, []byte, []byte) error

	// EnvironmentStore callbacks
	OnEnsureEnvironment          func() error
	OnListEnvironments           func(filter.ListFilter) (tidal.Cursor[*models.Environment], error)
	OnListModelEnvironments      func(ulid.ULID) (tidal.Cursor[*models.Environment], error)
	OnCreateEnvironment          func(*models.Environment) (sql.Result, error)
	OnEnvironmentExists          func(sql.NamedArg) (ulid.ULID, error)
	OnSetDefaultEnvironment      func(sql.NamedArg) error
	OnRetrieveDefaultEnvironment func() (*models.Environment, error)
	OnRetrieveEnvironment        func(sql.NamedArg) (*models.Environment, error)
	OnUpdateEnvironment          func(*models.Environment) error
	OnDeleteEnvironment          func(sql.NamedArg) (sql.Result, error)

	// ExperimentPromptStore callbacks
	OnListExperimentPrompts    func(filter.ListFilter) (tidal.Cursor[*models.ExperimentPrompt], error)
	OnCreateExperimentPrompt   func(*models.ExperimentPrompt) (sql.Result, error)
	OnRetrieveExperimentPrompt func(ulid.ULID, ulid.ULID) (*models.ExperimentPrompt, error)
	OnDeleteExperimentPrompt   func(ulid.ULID, ulid.ULID) (sql.Result, error)

	// ExperimentResourceStore callbacks
	OnListExperimentResources    func(filter.ListFilter) (tidal.Cursor[*models.ExperimentResource], error)
	OnCreateExperimentResource   func(*models.ExperimentResource) (sql.Result, error)
	OnRetrieveExperimentResource func(ulid.ULID, ulid.ULID) (*models.ExperimentResource, error)
	OnDeleteExperimentResource   func(ulid.ULID, ulid.ULID) (sql.Result, error)
	OnCreateExperiments          func([]*models.Experiment) error

	// ExperimentStore callbacks
	OnListExperiments            func(filter.ListFilter) (tidal.Cursor[*models.Experiment], error)
	OnCreateExperiment           func(*models.Experiment) (sql.Result, error)
	OnExperimentExists           func(sql.NamedArg) (ulid.ULID, error)
	OnRetrieveExperiment         func(sql.NamedArg) (*models.Experiment, error)
	OnUpdateExperiment           func(*models.Experiment) error
	OnDeleteExperiment           func(sql.NamedArg) (sql.Result, error)
	OnUpdateExperimentStatus     func(ulid.ULID) error
	OnExperimentReady            func(ulid.ULID) error
	OnLoadExperimentCapabilities func(*models.Experiment) error

	// ExperimentTestCaseStore callbacks
	OnListTestCasesForExperiment func(sql.NamedArg, filter.ListFilter) (tidal.Cursor[*models.TestCase], error)
	OnListExperimentTestCases    func(filter.ListFilter) (tidal.Cursor[*models.ExperimentTestCase], error)
	OnCreateExperimentTestCase   func(*models.ExperimentTestCase) (sql.Result, error)
	OnRetrieveExperimentTestCase func(ulid.ULID, ulid.ULID) (*models.ExperimentTestCase, error)
	OnUpdateExperimentTestCase   func(*models.ExperimentTestCase) error
	OnDeleteExperimentTestCase   func(ulid.ULID, ulid.ULID) (sql.Result, error)

	// ExperimentToolStore callbacks
	OnListExperimentTools    func(filter.ListFilter) (tidal.Cursor[*models.ExperimentTool], error)
	OnCreateExperimentTool   func(*models.ExperimentTool) (sql.Result, error)
	OnRetrieveExperimentTool func(ulid.ULID, ulid.ULID) (*models.ExperimentTool, error)
	OnDeleteExperimentTool   func(ulid.ULID, ulid.ULID) (sql.Result, error)

	// GenerationStore callbacks
	OnListGenerations             func(filter.ListFilter) (tidal.Cursor[*models.Generation], error)
	OnListGenerationsForRelease   func(ulid.ULID, *filter.Filter) (tidal.Cursor[*models.Generation], error)
	OnCreateGeneration            func(*models.Generation) (sql.Result, error)
	OnRetrieveGeneration          func(ulid.ULID) (*models.Generation, error)
	OnRetrievePrevNextGenerations func(*models.Generation) (prev *models.Generation, next *models.Generation, err error)
	OnUpdateGeneration            func(*models.Generation) error
	OnDeleteGeneration            func(ulid.ULID) (sql.Result, error)

	// GenerationMediaStore callbacks
	OnListGenerationMedia     func(filter.ListFilter) (tidal.Cursor[*models.GenerationMedia], error)
	OnCreateGenerationMedia   func(*models.GenerationMedia) (sql.Result, error)
	OnRetrieveGenerationMedia func(ulid.ULID, ulid.ULID) (*models.GenerationMedia, error)
	OnDeleteGenerationMedia   func(ulid.ULID, ulid.ULID) (sql.Result, error)

	// GrantStore callbacks
	OnListGrants    func(filter.ListFilter) (tidal.Cursor[*models.Grant], error)
	OnCreateGrant   func(*models.Grant) (sql.Result, error)
	OnRetrieveGrant func(ulid.ULID) (*models.Grant, error)
	OnUpdateGrant   func(*models.Grant) error
	OnDeleteGrant   func(ulid.ULID) (sql.Result, error)
	OnRedeemGrant   func(string) (*models.Redemption, error)

	// IntegrationCategoryStore callbacks
	OnListIntegrationCategories   func(filter.ListFilter) (tidal.Cursor[*models.IntegrationCategory], error)
	OnCreateIntegrationCategory   func(*models.IntegrationCategory) (sql.Result, error)
	OnRetrieveIntegrationCategory func(ulid.ULID, ulid.ULID) (*models.IntegrationCategory, error)
	OnDeleteIntegrationCategory   func(ulid.ULID, ulid.ULID) (sql.Result, error)

	// IntegrationStore callbacks
	OnListIntegrations              func(filter.ListFilter) (tidal.Cursor[*models.Integration], error)
	OnCreateIntegration             func(*models.Integration) (sql.Result, error)
	OnRetrieveIntegration           func(ulid.ULID) (*models.Integration, error)
	OnUpdateIntegration             func(*models.Integration) error
	OnUpdateIntegrationStatus       func(ulid.ULID, provider.Status) error
	OnAtomicUpdateIntegrationStatus func(ulid.ULID, provider.Status, provider.Status) error
	OnDeleteIntegration             func(ulid.ULID) (sql.Result, error)

	// LicenseStore callbacks
	OnListLicenses    func(filter.ListFilter) (tidal.Cursor[*models.License], error)
	OnCreateLicense   func(*models.License) (sql.Result, error)
	OnRetrieveLicense func(sql.NamedArg) (*models.License, error)
	OnUpdateLicense   func(*models.License) error
	OnDeleteLicense   func(sql.NamedArg) (sql.Result, error)

	// MCPPromptStore callbacks
	OnListMCPPrompts    func(filter.ListFilter) (tidal.Cursor[*models.MCPPrompt], error)
	OnCreateMCPPrompt   func(*models.MCPPrompt) (sql.Result, error)
	OnRetrieveMCPPrompt func(ulid.ULID) (*models.MCPPrompt, error)
	OnUpdateMCPPrompt   func(*models.MCPPrompt) error
	OnDeleteMCPPrompt   func(ulid.ULID) (sql.Result, error)

	// MCPResourceStore callbacks
	OnListMCPResources    func(filter.ListFilter) (tidal.Cursor[*models.MCPResource], error)
	OnCreateMCPResource   func(*models.MCPResource) (sql.Result, error)
	OnRetrieveMCPResource func(ulid.ULID) (*models.MCPResource, error)
	OnUpdateMCPResource   func(*models.MCPResource) error
	OnDeleteMCPResource   func(ulid.ULID) (sql.Result, error)

	// MCPToolStore callbacks
	OnListMCPTools    func(filter.ListFilter) (tidal.Cursor[*models.MCPTool], error)
	OnCreateMCPTool   func(*models.MCPTool) (sql.Result, error)
	OnRetrieveMCPTool func(ulid.ULID) (*models.MCPTool, error)
	OnUpdateMCPTool   func(*models.MCPTool) error
	OnDeleteMCPTool   func(ulid.ULID) (sql.Result, error)

	// MediaStore callbacks
	OnListMedia            func(filter.ListFilter) (tidal.Cursor[*models.Media], error)
	OnCreateMedia          func(*models.Media) (sql.Result, error)
	OnRetrieveMedia        func(ulid.ULID) (*models.Media, error)
	OnRetrieveMediaByURI   func(string) (*models.Media, error)
	OnCountMediaByChecksum func([]byte) (int64, error)
	OnUpdateMedia          func(*models.Media) error
	OnDeleteMedia          func(ulid.ULID) (sql.Result, error)
	OnSearchMedia          func(string, filter.ListFilter) (tidal.Cursor[*models.Media], error)

	// MetricStore callbacks
	OnListMetrics              func(filter.ListFilter) (tidal.Cursor[*models.Metric], error)
	OnListMetricsForTask       func(any, *filter.Filter) (tidal.Cursor[*models.Metric], error)
	OnListSystemMetricsForTask func(any, *filter.Filter) ([]int16, error)
	OnCreateMetric             func(*models.Metric) (sql.Result, error)
	OnRetrieveMetric           func(sql.NamedArg) (*models.Metric, error)
	OnUpdateMetric             func(*models.Metric) error
	OnDeleteMetric             func(sql.NamedArg) (sql.Result, error)

	// NotificationStore callbacks
	OnListNotifications    func(filter.ListFilter) (tidal.Cursor[*models.Notification], error)
	OnMarkAllNotifications func(ulid.ULID, bool) (sql.Result, error)
	OnCreateNotification   func(*models.Notification) (sql.Result, error)
	OnRetrieveNotification func(ulid.ULID) (*models.Notification, error)
	OnUpdateNotification   func(*models.Notification) error
	OnDeleteNotification   func(ulid.ULID) (sql.Result, error)

	// ModelStore callbacks
	OnModelExistsByName func(string, *ulid.ULID) (ulid.ULID, error)
	OnListModels        func(filter.ListFilter) (tidal.Cursor[*models.Model], error)
	OnCreateModel       func(*models.Model) (sql.Result, error)
	OnRetrieveModel     func(sql.NamedArg) (*models.Model, error)
	OnUpdateModel       func(*models.Model) error
	OnDeleteModel       func(sql.NamedArg) (sql.Result, error)

	// ModelGovernancePolicyStore callbacks
	OnListModelGovernancePolicies   func(filter.ListFilter) (tidal.Cursor[*models.ModelGovernancePolicy], error)
	OnCreateModelGovernancePolicy   func(*models.ModelGovernancePolicy) (sql.Result, error)
	OnRetrieveModelGovernancePolicy func(ulid.ULID) (*models.ModelGovernancePolicy, error)
	OnUpdateModelGovernancePolicy   func(*models.ModelGovernancePolicy) error
	OnDeleteModelGovernancePolicy   func(ulid.ULID) (sql.Result, error)

	// ModelRestrictionsStore callbacks
	OnListModelRestrictions  func(ulid.ULID) (tidal.Cursor[*models.ModelGovernancePolicy], error)
	OnRestrictModel          func(ulid.ULID, ulid.ULID) error
	OnDeleteModelRestriction func(ulid.ULID, ulid.ULID) error

	// ProviderStore callbacks
	OnListProviders               func(filter.ListFilter) (tidal.Cursor[*models.Provider], error)
	OnCreateProvider              func(*models.Provider) (sql.Result, error)
	OnRetrieveProvider            func(sql.NamedArg) (*models.Provider, error)
	OnUpdateProvider              func(*models.Provider) error
	OnUpdateProviderStatus        func(sql.NamedArg, provider.Status) error
	OnUpdateProviderCatalogCached func(sql.NamedArg, time.Time) error
	OnDeleteProvider              func(sql.NamedArg) (sql.Result, error)
	OnProviderExists              func(sql.NamedArg) (ulid.ULID, error)
	OnSetDefaultProvider          func(any) error
	OnRetrieveDefaultProvider     func() (*models.Provider, error)

	// ProviderCredentialStore callbacks
	OnListProviderCredentials           func(filter.ListFilter) (tidal.Cursor[*models.ProviderCredential], error)
	OnCreateProviderCredential          func(*models.ProviderCredential) (sql.Result, error)
	OnRetrieveProviderCredential        func(ulid.ULID, ulid.ULID) (*models.ProviderCredential, error)
	OnUpdateProviderCredential          func(*models.ProviderCredential) error
	OnUpdateProviderCredentialLastUsed  func(ulid.ULID, ulid.ULID, time.Time) error
	OnUpdateProviderCredentialStatus    func(ulid.ULID, ulid.ULID, provider.Status) error
	OnSetDefaultProviderCredential      func(ulid.ULID, ulid.ULID) error
	OnRetrieveDefaultProviderCredential func(ulid.ULID) (*models.ProviderCredential, error)
	OnDeleteProviderCredential          func(ulid.ULID, ulid.ULID) (sql.Result, error)

	// ReviewStore callbacks
	OnListReviews    func(filter.ListFilter) (tidal.Cursor[*models.Review], error)
	OnCreateReview   func(*models.Review) (sql.Result, error)
	OnRetrieveReview func(ulid.ULID) (*models.Review, error)
	OnUpdateReview   func(*models.Review) error
	OnDeleteReview   func(ulid.ULID) (sql.Result, error)

	// SchemaStore callbacks
	OnListSchemas    func(filter.ListFilter) (tidal.Cursor[*models.Schema], error)
	OnCreateSchema   func(*models.Schema) (sql.Result, error)
	OnRetrieveSchema func(sql.NamedArg) (*models.Schema, error)
	OnUpdateSchema   func(*models.Schema) error
	OnDeleteSchema   func(sql.NamedArg) (sql.Result, error)

	// ScoreStore callbacks
	OnListScores         func(filter.ListFilter) (tidal.Cursor[*models.Score], error)
	OnListScoreSummaries func(metricID ulid.ULID) (summaries []*models.ScoreSummary, err error)
	OnCreateScore        func(*models.Score) (sql.Result, error)
	OnRetrieveScore      func(ulid.ULID, ulid.ULID, ulid.ULID) (*models.Score, error)
	OnUpsertScore        func(*models.Score) error
	OnUpdateScore        func(*models.Score) error
	OnDeleteScore        func(ulid.ULID, ulid.ULID, ulid.ULID) (sql.Result, error)

	// ReleaseStore callbacks
	OnListReleases        func(filter.ListFilter) (tidal.Cursor[*models.Release], error)
	OnListModelReleases   func(ulid.ULID, *filter.Filter) (tidal.Cursor[*models.Release], error)
	OnListReleasesForTask func(sql.NamedArg, *filter.Filter) (tidal.Cursor[*models.Release], error)
	OnCreateRelease       func(*models.Release) error
	OnRetrieveRelease     func(ulid.ULID) (*models.Release, error)
	OnUpdateRelease       func(*models.Release) error
	OnDeleteRelease       func(ulid.ULID) (sql.Result, error)
	OnLatestRelease       func(sql.NamedArg, ulid.ULID) (*models.Release, error)
	OnCloneRelease        func(*models.Release, ulid.ULID) (*models.Release, error)

	// TaskStore callbacks
	OnListTasks                func(filter.ListFilter) (tidal.Cursor[*models.Task], error)
	OnCreateTask               func(*models.Task) (sql.Result, error)
	OnTaskExists               func(sql.NamedArg) (ulid.ULID, error)
	OnRetrieveTask             func(sql.NamedArg) (*models.Task, error)
	OnUpdateTask               func(*models.Task) error
	OnDeleteTask               func(sql.NamedArg) (sql.Result, error)
	OnVerifyAndUpdateTaskState func(ulid.ULID) error
	OnNextExperimentName       func(sql.NamedArg) (string, error)
	OnCreateCompassAgentTasks  func([]*models.Task) ([]*models.Task, error)

	// TaskTestCaseStore callbacks
	OnListTestCasesForTask func(sql.NamedArg, filter.ListFilter) (tidal.Cursor[*models.TestCase], error)
	OnListTaskTestCases    func(filter.ListFilter) (tidal.Cursor[*models.TaskTestCase], error)
	OnCreateTaskTestCase   func(*models.TaskTestCase) (sql.Result, error)
	OnRetrieveTaskTestCase func(ulid.ULID, ulid.ULID) (*models.TaskTestCase, error)
	OnDeleteTaskTestCase   func(ulid.ULID, ulid.ULID) (sql.Result, error)

	// TestCaseAttachmentStore callbacks
	OnListTestCaseAttachments    func(filter.ListFilter) (tidal.Cursor[*models.TestCaseAttachment], error)
	OnCreateTestCaseAttachment   func(*models.TestCaseAttachment) (sql.Result, error)
	OnRetrieveTestCaseAttachment func(ulid.ULID, ulid.ULID) (*models.TestCaseAttachment, error)
	OnDeleteTestCaseAttachment   func(ulid.ULID, ulid.ULID) (sql.Result, error)

	// TestCaseStore callbacks
	OnListTestCases                 func(filter.ListFilter) (tidal.Cursor[*models.TestCase], error)
	OnCreateTestCase                func(*models.TestCase) (sql.Result, error)
	OnRetrieveLatestTestCaseVersion func(ulid.ULID) (*models.TestCaseVersion, error)
	OnRetrieveVersionForTestCase    func(ulid.ULID, int) (*models.TestCaseVersion, error)
	OnRetrieveTestCase              func(ulid.ULID) (*models.TestCase, error)
	OnUpdateTestCase                func(*models.TestCase) error
	OnDeleteTestCase                func(ulid.ULID) (sql.Result, error)
	OnCreateCompassTestCase         func(ulid.ULID, *models.TestCase, *models.TestCaseVersion) error
	OnPopulateTestCaseVersions      func([]*models.TestCase) error

	// TestCaseVersionStore callbacks
	OnListTestCaseVersions    func(filter.ListFilter) (tidal.Cursor[*models.TestCaseVersion], error)
	OnCreateTestCaseVersion   func(*models.TestCaseVersion) (sql.Result, error)
	OnRetrieveTestCaseVersion func(ulid.ULID) (*models.TestCaseVersion, error)
	OnUpdateTestCaseVersion   func(*models.TestCaseVersion) error
	OnDeleteTestCaseVersion   func(ulid.ULID) (sql.Result, error)

	// UsageStore callbacks
	OnListUsages      func(filter.ListFilter) (tidal.Cursor[*models.Usage], error)
	OnCreateUsage     func(*models.Usage) (sql.Result, error)
	OnRetrieveUsage   func(ulid.ULID) (*models.Usage, error)
	OnUpsertUsage     func(*models.Usage) (sql.Result, error)
	OnUpdateUsage     func(*models.Usage) error
	OnDeleteUsage     func(ulid.ULID) (sql.Result, error)
	OnAggregateUsages func(*models.Usage, []ulid.ULID) error
	OnRecordUsage     func(*models.Generation, string, string) error
	OnRecordToolUsage func(ulid.ULID, *models.Usage) error

	// UserStore callbacks
	OnListUsers      func(filter.ListFilter) (tidal.Cursor[*models.User], error)
	OnCreateUser     func(*models.User) (sql.Result, error)
	OnCreateUserAsIs func(*models.User) (sql.Result, error)
	OnRetrieveUser   func(sql.NamedArg) (*models.User, error)
	OnUpdateUser     func(*models.User) error
	OnDeleteUser     func(sql.NamedArg) (sql.Result, error)
}

func Open(uri *dsn.DSN) (*Store, error) {
	if uri != nil && uri.Provider != dsn.Mock {
		return nil, errors.ErrUnknownScheme
	}

	if uri == nil {
		uri = &dsn.DSN{Provider: dsn.Mock}
	}

	st := &Store{
		calls:    make(map[string]int),
		readOnly: uri.Options.ReadOnly(),
	}

	return st, nil
}

//===========================================================================
// Mock helper methods
//===========================================================================

// Reset all the calls and callbacks in the store.
func (s *Store) Reset() {
	s.calls = nil
	s.calls = make(map[string]int)

	v := reflect.ValueOf(s).Elem()
	t := v.Type()
	for _, f := range reflect.VisibleFields(t) {
		if strings.HasPrefix(f.Name, "On") && f.Type.Kind() == reflect.Func {
			fv := v.FieldByIndex(f.Index)
			fv.SetZero()
		}
	}
}

// Assert that the expected number of calls were made to the given method.
func (s *Store) AssertCalls(t testing.TB, method string, expected int) {
	require.Equal(t, expected, s.calls[method], "expected %d calls to %s, got %d", expected, method, s.calls[method])
}

// AssertNotCalled fails if the method was called one or more times.
func (s *Store) AssertNotCalled(t testing.TB, method string) {
	require.Zero(t, s.calls[method], "expected no calls to %s, got %d", method, s.calls[method])
}

// NOTE: Do not use this method unless you absolutely need to. Instead, use
// [store.OpenMock] to open a mock store and provide the [store.Store] and
// backend [Store] interfaces together, so that the user can use the store to
// interact with the database and use the backend mock store to set hooks and
// assert on the database interactions.
//
// A helper to return the mock store from a transaction that was created by the
// mock store. This is useful when you need to use the Assert* methods on the
// mock store from a transaction that was created by the mock store, but you
// opened the mock store using [store.Open]("mock:///") rather than [Open] to
// simulate a production store, which provides the [Store] interface which
// does not have Assert* methods.
func FromTx(t conn.Tx) (_ *Store, ok bool) {
	mtx, ok := t.(*tx)
	if !ok {
		return nil, false
	}
	return mtx.Store, true
}

//===========================================================================
// Store
//===========================================================================

func (s *Store) Close() error {
	s.calls[Close]++
	if s.OnClose != nil {
		return s.OnClose()
	}
	return nil
}

func (s *Store) SQLDB() *sql.DB {
	s.calls[SQLDB]++
	if s.OnSQLDB != nil {
		return s.OnSQLDB()
	}
	return nil
}

func (s *Store) Provider() string {
	s.calls[Provider]++
	if s.OnProvider != nil {
		return s.OnProvider()
	}
	return dsn.Mock
}

func (s *Store) BeginTx(ctx context.Context, opts *sql.TxOptions) (conn.Tx, error) {
	s.calls[BeginTx]++
	if s.OnBeginTx != nil {
		return s.OnBeginTx(ctx, opts)
	}
	return &tx{Store: s}, nil
}

func (s *Store) BeginReadTx(ctx context.Context) (conn.Tx, error) {
	s.calls[BeginReadTx]++
	if s.OnBeginReadTx != nil {
		return s.OnBeginReadTx(ctx)
	}
	return s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
}

func (s *Store) WithTx(ctx context.Context, opts *sql.TxOptions, fn func(conn.Tx) error) (err error) {
	s.calls[WithTx]++
	if s.OnWithTx != nil {
		return s.OnWithTx(ctx, opts, fn)
	}

	var tx conn.Tx
	if tx, err = s.BeginTx(ctx, opts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) WithReadTx(ctx context.Context, fn func(conn.Tx) error) error {
	s.calls[WithReadTx]++
	if s.OnWithReadTx != nil {
		return s.OnWithReadTx(ctx, fn)
	}
	return s.WithTx(ctx, &sql.TxOptions{ReadOnly: true}, fn)
}

//===========================================================================
// Tx
//===========================================================================

type tx struct {
	*Store
}

func (tx *tx) Commit() error {
	tx.calls[Commit]++
	if tx.OnCommit != nil {
		return tx.OnCommit()
	}
	return nil
}

func (tx *tx) Rollback() error {
	tx.calls[Rollback]++
	if tx.OnRollback != nil {
		return tx.OnRollback()
	}
	return nil
}

func (tx *tx) Query(query string, args ...sql.NamedArg) (*sql.Rows, error) {
	if tx.OnQuery != nil {
		tx.calls[Query]++
		return tx.OnQuery(query, args...)
	}
	panic(errors.Fmt("%s callback is not mocked", Query))
}

func (tx *tx) QueryRow(query string, args ...sql.NamedArg) *conn.Row {
	if tx.OnQueryRow != nil {
		tx.calls[QueryRow]++
		return tx.OnQueryRow(query, args...)
	}
	panic(errors.Fmt("%s callback is not mocked", QueryRow))
}

func (tx *tx) Exec(query string, args ...sql.NamedArg) (sql.Result, error) {
	if tx.OnExec != nil {
		tx.calls[Exec]++
		return tx.OnExec(query, args...)
	}
	panic(errors.Fmt("%s callback is not mocked", Exec))
}

//===========================================================================
// Writable Helpers
//===========================================================================

// Fails if the store is configured as readonly. Simulates a production db's
// behavior of blocking writes when the db is in readonly mode. Must be called
// at the top of write methods added to the mock store's On* callbacks.
func (s *Store) assertWritable() error {
	if s.readOnly {
		return errors.ErrReadOnly
	}
	return nil
}

// AdditionalReadOnlyWriteMethods lists mock.Store write methods that call
// [Store.assertWritable] but do not match Create/Update/Delete name prefixes.
var AdditionalReadOnlyWriteMethods = []string{
	MarkCofferKeyRetired,
	LockCofferTables,
	CompareAndSwapCofferSecret,
	RedeemGrant,
	AtomicUpdateIntegrationStatus,
	VerifyAndUpdateTaskState,
}
