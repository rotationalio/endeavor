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
// Write methods (Create*/Update*/Delete*) enforce readonly mode and return errors.ErrReadOnly
// before invoking callbacks.
package mock

import (
	"context"
	"database/sql"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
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

	// EnvironmentStore callbacks
	OnListEnvironments    func(filter.ListFilter) (tidal.Cursor[*models.Environment], error)
	OnCreateEnvironment   func(*models.Environment) (sql.Result, error)
	OnRetrieveEnvironment func(ulid.ULID) (*models.Environment, error)
	OnUpdateEnvironment   func(*models.Environment) error
	OnDeleteEnvironment   func(ulid.ULID) (sql.Result, error)

	// ExperimentStore callbacks
	OnListExperiments    func(filter.ListFilter) (tidal.Cursor[*models.Experiment], error)
	OnCreateExperiment   func(*models.Experiment) (sql.Result, error)
	OnExperimentExists   func(sql.NamedArg) (ulid.ULID, error)
	OnRetrieveExperiment func(sql.NamedArg) (*models.Experiment, error)
	OnUpdateExperiment   func(*models.Experiment) error
	OnDeleteExperiment   func(sql.NamedArg) (sql.Result, error)

	// GenerationStore callbacks
	OnListGenerations    func(filter.ListFilter) (tidal.Cursor[*models.Generation], error)
	OnCreateGeneration   func(*models.Generation) (sql.Result, error)
	OnRetrieveGeneration func(ulid.ULID) (*models.Generation, error)
	OnUpdateGeneration   func(*models.Generation) error
	OnDeleteGeneration   func(ulid.ULID) (sql.Result, error)

	// GrantStore callbacks
	OnListGrants    func(filter.ListFilter) (tidal.Cursor[*models.Grant], error)
	OnCreateGrant   func(*models.Grant) (sql.Result, error)
	OnRetrieveGrant func(ulid.ULID) (*models.Grant, error)
	OnUpdateGrant   func(*models.Grant) error
	OnDeleteGrant   func(ulid.ULID) (sql.Result, error)
	OnRedeemGrant   func(string) (*models.Redemption, error)

	// IntegrationStore callbacks
	OnListIntegrations              func(filter.ListFilter) (tidal.Cursor[*models.Integration], error)
	OnCreateIntegration             func(*models.Integration) (sql.Result, error)
	OnRetrieveIntegration           func(ulid.ULID) (*models.Integration, error)
	OnUpdateIntegration             func(*models.Integration) error
	OnUpdateIntegrationStatus       func(ulid.ULID, enum.IntegrationStatus) error
	OnAtomicUpdateIntegrationStatus func(ulid.ULID, enum.IntegrationStatus, enum.IntegrationStatus) error
	OnDeleteIntegration             func(ulid.ULID) (sql.Result, error)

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
	OnListMedia     func(filter.ListFilter) (tidal.Cursor[*models.Media], error)
	OnCreateMedia   func(*models.Media) (sql.Result, error)
	OnRetrieveMedia func(ulid.ULID) (*models.Media, error)
	OnUpdateMedia   func(*models.Media) error
	OnDeleteMedia   func(ulid.ULID) (sql.Result, error)

	// MetricStore callbacks
	OnListMetrics              func(filter.ListFilter) (tidal.Cursor[*models.Metric], error)
	OnCreateMetric             func(*models.Metric) (sql.Result, error)
	OnRetrieveMetric           func(ulid.ULID) (*models.Metric, error)
	OnRetrieveMetricByTaskSlug func(ulid.ULID, string) (*models.Metric, error)
	OnUpdateMetric             func(*models.Metric) error
	OnDeleteMetric             func(ulid.ULID) (sql.Result, error)

	// NotificationStore callbacks
	OnListNotifications  func(filter.ListFilter) (tidal.Cursor[*models.Notification], error)
	OnCreateNotification func(*models.Notification) (sql.Result, error)
	OnRetrieveNotification          func(ulid.ULID) (*models.Notification, error)
	OnUpdateNotification            func(*models.Notification) error
	OnDeleteNotification            func(ulid.ULID) (sql.Result, error)

	// LicenseStore callbacks
	OnListLicenses    func(filter.ListFilter) (tidal.Cursor[*models.License], error)
	OnCreateLicense   func(*models.License) (sql.Result, error)
	OnRetrieveLicense func(ulid.ULID) (*models.License, error)
	OnUpdateLicense   func(*models.License) error
	OnDeleteLicense   func(ulid.ULID) (sql.Result, error)

	// ModelStore callbacks
	OnListModels    func(filter.ListFilter) (tidal.Cursor[*models.Model], error)
	OnCreateModel   func(*models.Model) (sql.Result, error)
	OnRetrieveModel func(ulid.ULID) (*models.Model, error)
	OnUpdateModel   func(*models.Model) error
	OnDeleteModel   func(ulid.ULID) (sql.Result, error)

	// ProviderStore callbacks
	OnListProviders    func(filter.ListFilter) (tidal.Cursor[*models.Provider], error)
	OnCreateProvider   func(*models.Provider) (sql.Result, error)
	OnRetrieveProvider func(ulid.ULID) (*models.Provider, error)
	OnUpdateProvider   func(*models.Provider) error
	OnDeleteProvider   func(ulid.ULID) (sql.Result, error)

	// SchemaStore callbacks
	OnListSchemas    func(filter.ListFilter) (tidal.Cursor[*models.Schema], error)
	OnCreateSchema   func(*models.Schema) (sql.Result, error)
	OnRetrieveSchema func(ulid.ULID) (*models.Schema, error)
	OnUpdateSchema   func(*models.Schema) error
	OnDeleteSchema   func(ulid.ULID) (sql.Result, error)

	// TaskStore callbacks
	OnListTasks                func(filter.ListFilter) (tidal.Cursor[*models.Task], error)
	OnCreateTask               func(*models.Task) (sql.Result, error)
	OnTaskExists               func(sql.NamedArg) (ulid.ULID, error)
	OnRetrieveTask             func(sql.NamedArg) (*models.Task, error)
	OnUpdateTask               func(*models.Task) error
	OnDeleteTask               func(sql.NamedArg) (sql.Result, error)
	OnVerifyAndUpdateTaskState func(ulid.ULID) error

	// TaskVersionStore callbacks
	OnListTaskVersions    func(filter.ListFilter) (tidal.Cursor[*models.TaskVersion], error)
	OnCreateTaskVersion   func(*models.TaskVersion) (sql.Result, error)
	OnRetrieveTaskVersion func(ulid.ULID) (*models.TaskVersion, error)
	OnUpdateTaskVersion   func(*models.TaskVersion) error
	OnDeleteTaskVersion   func(ulid.ULID) (sql.Result, error)

	// TestCaseStore callbacks
	OnListTestCases    func(filter.ListFilter) (tidal.Cursor[*models.TestCase], error)
	OnCreateTestCase   func(*models.TestCase) (sql.Result, error)
	OnRetrieveTestCase func(ulid.ULID) (*models.TestCase, error)
	OnUpdateTestCase   func(*models.TestCase) error
	OnDeleteTestCase   func(ulid.ULID) (sql.Result, error)

	// TestCaseVersionStore callbacks
	OnListTestCaseVersions    func(filter.ListFilter) (tidal.Cursor[*models.TestCaseVersion], error)
	OnCreateTestCaseVersion   func(*models.TestCaseVersion) (sql.Result, error)
	OnRetrieveTestCaseVersion func(ulid.ULID) (*models.TestCaseVersion, error)
	OnUpdateTestCaseVersion   func(*models.TestCaseVersion) error
	OnDeleteTestCaseVersion   func(ulid.ULID) (sql.Result, error)

	// ReviewStore callbacks
	OnListReviews    func(filter.ListFilter) (tidal.Cursor[*models.Review], error)
	OnCreateReview   func(*models.Review) (sql.Result, error)
	OnRetrieveReview func(ulid.ULID) (*models.Review, error)
	OnUpdateReview   func(*models.Review) error
	OnDeleteReview   func(ulid.ULID) (sql.Result, error)

	// UsageStore callbacks
	OnListUsages    func(filter.ListFilter) (tidal.Cursor[*models.Usage], error)
	OnCreateUsage   func(*models.Usage) (sql.Result, error)
	OnRetrieveUsage func(ulid.ULID) (*models.Usage, error)
	OnUpdateUsage   func(*models.Usage) error
	OnDeleteUsage   func(ulid.ULID) (sql.Result, error)

	// UserStore callbacks
	OnListUsers    func(filter.ListFilter) (tidal.Cursor[*models.User], error)
	OnCreateUser   func(*models.User) (sql.Result, error)
	OnRetrieveUser func(ulid.ULID) (*models.User, error)
	OnUpdateUser   func(*models.User) error
	OnDeleteUser   func(ulid.ULID) (sql.Result, error)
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

// Fails if the store is configured as readonly. Simulates a production db's
// behavior of blocking writes when the db is in readonly mode. Must be called
// at the top of write methods added to the mock store's On* callbacks.
func (s *Store) assertWritable() error {
	if s.readOnly {
		return errors.ErrReadOnly
	}
	return nil
}

//===========================================================================
// AgentStore
//===========================================================================

const (
	ListAgents    = "ListAgents"
	CreateAgent   = "CreateAgent"
	AgentExists   = "AgentExists"
	RetrieveAgent = "RetrieveAgent"
	UpdateAgent   = "UpdateAgent"
	DeleteAgent   = "DeleteAgent"
)

func (s *Store) ListAgents(filter filter.ListFilter) (tidal.Cursor[*models.Agent], error) {
	if s.OnListAgents != nil {
		s.calls[ListAgents]++
		return s.OnListAgents(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListAgents))
}

func (s *Store) CreateAgent(agent *models.Agent) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateAgent != nil {
		s.calls[CreateAgent]++
		return s.OnCreateAgent(agent)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateAgent))
}

func (s *Store) AgentExists(arg sql.NamedArg) (ulid.ULID, error) {
	if s.OnAgentExists != nil {
		s.calls[AgentExists]++
		return s.OnAgentExists(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", AgentExists))
}

func (s *Store) RetrieveAgent(arg sql.NamedArg) (*models.Agent, error) {
	if s.OnRetrieveAgent != nil {
		s.calls[RetrieveAgent]++
		return s.OnRetrieveAgent(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveAgent))
}

func (s *Store) UpdateAgent(agent *models.Agent) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateAgent != nil {
		s.calls[UpdateAgent]++
		return s.OnUpdateAgent(agent)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateAgent))
}

func (s *Store) DeleteAgent(arg sql.NamedArg) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteAgent != nil {
		s.calls[DeleteAgent]++
		return s.OnDeleteAgent(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteAgent))
}

//===========================================================================
// BAOStore
//===========================================================================

const (
	ListBAOs    = "ListBAOs"
	CreateBAO   = "CreateBAO"
	RetrieveBAO = "RetrieveBAO"
	UpdateBAO   = "UpdateBAO"
	DeleteBAO   = "DeleteBAO"
)

func (s *Store) ListBAOs(filter filter.ListFilter) (tidal.Cursor[*models.BAO], error) {
	if s.OnListBAOs != nil {
		s.calls[ListBAOs]++
		return s.OnListBAOs(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListBAOs))
}

func (s *Store) CreateBAO(bao *models.BAO) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateBAO != nil {
		s.calls[CreateBAO]++
		return s.OnCreateBAO(bao)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateBAO))
}

func (s *Store) RetrieveBAO(id ulid.ULID) (*models.BAO, error) {
	if s.OnRetrieveBAO != nil {
		s.calls[RetrieveBAO]++
		return s.OnRetrieveBAO(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveBAO))
}

func (s *Store) UpdateBAO(bao *models.BAO) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateBAO != nil {
		s.calls[UpdateBAO]++
		return s.OnUpdateBAO(bao)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateBAO))
}

func (s *Store) DeleteBAO(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteBAO != nil {
		s.calls[DeleteBAO]++
		return s.OnDeleteBAO(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteBAO))
}

//===========================================================================
// CategoryStore
//===========================================================================

const (
	ListCategories   = "ListCategories"
	CreateCategory   = "CreateCategory"
	RetrieveCategory = "RetrieveCategory"
	UpdateCategory   = "UpdateCategory"
	DeleteCategory   = "DeleteCategory"
)

func (s *Store) ListCategories(filter filter.ListFilter) (tidal.Cursor[*models.Category], error) {
	if s.OnListCategories != nil {
		s.calls[ListCategories]++
		return s.OnListCategories(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListCategories))
}

func (s *Store) CreateCategory(category *models.Category) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateCategory != nil {
		s.calls[CreateCategory]++
		return s.OnCreateCategory(category)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateCategory))
}

func (s *Store) RetrieveCategory(id ulid.ULID) (*models.Category, error) {
	if s.OnRetrieveCategory != nil {
		s.calls[RetrieveCategory]++
		return s.OnRetrieveCategory(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveCategory))
}

func (s *Store) UpdateCategory(category *models.Category) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateCategory != nil {
		s.calls[UpdateCategory]++
		return s.OnUpdateCategory(category)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateCategory))
}

func (s *Store) DeleteCategory(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteCategory != nil {
		s.calls[DeleteCategory]++
		return s.OnDeleteCategory(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteCategory))
}

//===========================================================================
// CommentStore
//===========================================================================

const (
	ListComments    = "ListComments"
	CreateComment   = "CreateComment"
	RetrieveComment = "RetrieveComment"
	UpdateComment   = "UpdateComment"
	DeleteComment   = "DeleteComment"
)

func (s *Store) ListComments(filter filter.ListFilter) (tidal.Cursor[*models.Comment], error) {
	if s.OnListComments != nil {
		s.calls[ListComments]++
		return s.OnListComments(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListComments))
}

func (s *Store) CreateComment(comment *models.Comment) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateComment != nil {
		s.calls[CreateComment]++
		return s.OnCreateComment(comment)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateComment))
}

func (s *Store) RetrieveComment(id ulid.ULID) (*models.Comment, error) {
	if s.OnRetrieveComment != nil {
		s.calls[RetrieveComment]++
		return s.OnRetrieveComment(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveComment))
}

func (s *Store) UpdateComment(comment *models.Comment) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateComment != nil {
		s.calls[UpdateComment]++
		return s.OnUpdateComment(comment)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateComment))
}

func (s *Store) DeleteComment(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteComment != nil {
		s.calls[DeleteComment]++
		return s.OnDeleteComment(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteComment))
}

//===========================================================================
// EnvironmentStore
//===========================================================================

const (
	ListEnvironments    = "ListEnvironments"
	CreateEnvironment   = "CreateEnvironment"
	RetrieveEnvironment = "RetrieveEnvironment"
	UpdateEnvironment   = "UpdateEnvironment"
	DeleteEnvironment   = "DeleteEnvironment"
)

func (s *Store) ListEnvironments(filter filter.ListFilter) (tidal.Cursor[*models.Environment], error) {
	if s.OnListEnvironments != nil {
		s.calls[ListEnvironments]++
		return s.OnListEnvironments(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListEnvironments))
}

func (s *Store) CreateEnvironment(environment *models.Environment) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateEnvironment != nil {
		s.calls[CreateEnvironment]++
		return s.OnCreateEnvironment(environment)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateEnvironment))
}

func (s *Store) RetrieveEnvironment(id ulid.ULID) (*models.Environment, error) {
	if s.OnRetrieveEnvironment != nil {
		s.calls[RetrieveEnvironment]++
		return s.OnRetrieveEnvironment(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveEnvironment))
}

func (s *Store) UpdateEnvironment(environment *models.Environment) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateEnvironment != nil {
		s.calls[UpdateEnvironment]++
		return s.OnUpdateEnvironment(environment)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateEnvironment))
}

func (s *Store) DeleteEnvironment(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteEnvironment != nil {
		s.calls[DeleteEnvironment]++
		return s.OnDeleteEnvironment(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteEnvironment))
}

//===========================================================================
// ExperimentStore
//===========================================================================

const (
	ListExperiments    = "ListExperiments"
	CreateExperiment   = "CreateExperiment"
	ExperimentExists   = "ExperimentExists"
	RetrieveExperiment = "RetrieveExperiment"
	UpdateExperiment   = "UpdateExperiment"
	DeleteExperiment   = "DeleteExperiment"
)

func (s *Store) ListExperiments(filter filter.ListFilter) (tidal.Cursor[*models.Experiment], error) {
	if s.OnListExperiments != nil {
		s.calls[ListExperiments]++
		return s.OnListExperiments(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListExperiments))
}

func (s *Store) CreateExperiment(experiment *models.Experiment) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateExperiment != nil {
		s.calls[CreateExperiment]++
		return s.OnCreateExperiment(experiment)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateExperiment))
}

func (s *Store) ExperimentExists(arg sql.NamedArg) (ulid.ULID, error) {
	if s.OnExperimentExists != nil {
		s.calls[ExperimentExists]++
		return s.OnExperimentExists(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", ExperimentExists))
}

func (s *Store) RetrieveExperiment(arg sql.NamedArg) (*models.Experiment, error) {
	if s.OnRetrieveExperiment != nil {
		s.calls[RetrieveExperiment]++
		return s.OnRetrieveExperiment(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveExperiment))
}

func (s *Store) UpdateExperiment(experiment *models.Experiment) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateExperiment != nil {
		s.calls[UpdateExperiment]++
		return s.OnUpdateExperiment(experiment)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateExperiment))
}

func (s *Store) DeleteExperiment(arg sql.NamedArg) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteExperiment != nil {
		s.calls[DeleteExperiment]++
		return s.OnDeleteExperiment(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteExperiment))
}

//===========================================================================
// GenerationStore
//===========================================================================

const (
	ListGenerations    = "ListGenerations"
	CreateGeneration   = "CreateGeneration"
	RetrieveGeneration = "RetrieveGeneration"
	UpdateGeneration   = "UpdateGeneration"
	DeleteGeneration   = "DeleteGeneration"
)

func (s *Store) ListGenerations(filter filter.ListFilter) (tidal.Cursor[*models.Generation], error) {
	if s.OnListGenerations != nil {
		s.calls[ListGenerations]++
		return s.OnListGenerations(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListGenerations))
}

func (s *Store) CreateGeneration(generation *models.Generation) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateGeneration != nil {
		s.calls[CreateGeneration]++
		return s.OnCreateGeneration(generation)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateGeneration))
}

func (s *Store) RetrieveGeneration(id ulid.ULID) (*models.Generation, error) {
	if s.OnRetrieveGeneration != nil {
		s.calls[RetrieveGeneration]++
		return s.OnRetrieveGeneration(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveGeneration))
}

func (s *Store) UpdateGeneration(generation *models.Generation) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateGeneration != nil {
		s.calls[UpdateGeneration]++
		return s.OnUpdateGeneration(generation)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateGeneration))
}

func (s *Store) DeleteGeneration(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteGeneration != nil {
		s.calls[DeleteGeneration]++
		return s.OnDeleteGeneration(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteGeneration))
}

//===========================================================================
// GrantStore
//===========================================================================

const (
	ListGrants    = "ListGrants"
	CreateGrant   = "CreateGrant"
	RetrieveGrant = "RetrieveGrant"
	UpdateGrant   = "UpdateGrant"
	DeleteGrant   = "DeleteGrant"
	RedeemGrant   = "RedeemGrant"
)

func (s *Store) ListGrants(filter filter.ListFilter) (tidal.Cursor[*models.Grant], error) {
	if s.OnListGrants != nil {
		s.calls[ListGrants]++
		return s.OnListGrants(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListGrants))
}

func (s *Store) CreateGrant(grant *models.Grant) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateGrant != nil {
		s.calls[CreateGrant]++
		return s.OnCreateGrant(grant)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateGrant))
}

func (s *Store) RetrieveGrant(id ulid.ULID) (*models.Grant, error) {
	if s.OnRetrieveGrant != nil {
		s.calls[RetrieveGrant]++
		return s.OnRetrieveGrant(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveGrant))
}

func (s *Store) UpdateGrant(grant *models.Grant) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateGrant != nil {
		s.calls[UpdateGrant]++
		return s.OnUpdateGrant(grant)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateGrant))
}

func (s *Store) DeleteGrant(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteGrant != nil {
		s.calls[DeleteGrant]++
		return s.OnDeleteGrant(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteGrant))
}

func (s *Store) RedeemGrant(rawToken string) (*models.Redemption, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnRedeemGrant != nil {
		s.calls[RedeemGrant]++
		return s.OnRedeemGrant(rawToken)
	}
	panic(errors.Fmt("%s callback is not mocked", RedeemGrant))
}

//===========================================================================
// IntegrationStore
//===========================================================================

const (
	ListIntegrations              = "ListIntegrations"
	CreateIntegration             = "CreateIntegration"
	RetrieveIntegration           = "RetrieveIntegration"
	UpdateIntegration             = "UpdateIntegration"
	UpdateIntegrationStatus       = "UpdateIntegrationStatus"
	AtomicUpdateIntegrationStatus = "AtomicUpdateIntegrationStatus"
	DeleteIntegration             = "DeleteIntegration"
)

func (s *Store) ListIntegrations(filter filter.ListFilter) (tidal.Cursor[*models.Integration], error) {
	if s.OnListIntegrations != nil {
		s.calls[ListIntegrations]++
		return s.OnListIntegrations(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListIntegrations))
}

func (s *Store) CreateIntegration(integration *models.Integration) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateIntegration != nil {
		s.calls[CreateIntegration]++
		return s.OnCreateIntegration(integration)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateIntegration))
}

func (s *Store) RetrieveIntegration(id ulid.ULID) (*models.Integration, error) {
	if s.OnRetrieveIntegration != nil {
		s.calls[RetrieveIntegration]++
		return s.OnRetrieveIntegration(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveIntegration))
}

func (s *Store) UpdateIntegration(integration *models.Integration) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateIntegration != nil {
		s.calls[UpdateIntegration]++
		return s.OnUpdateIntegration(integration)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateIntegration))
}

func (s *Store) UpdateIntegrationStatus(id ulid.ULID, status enum.IntegrationStatus) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateIntegrationStatus != nil {
		s.calls[UpdateIntegrationStatus]++
		return s.OnUpdateIntegrationStatus(id, status)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateIntegrationStatus))
}

func (s *Store) AtomicUpdateIntegrationStatus(id ulid.ULID, expect, next enum.IntegrationStatus) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnAtomicUpdateIntegrationStatus != nil {
		s.calls[AtomicUpdateIntegrationStatus]++
		return s.OnAtomicUpdateIntegrationStatus(id, expect, next)
	}
	panic(errors.Fmt("%s callback is not mocked", AtomicUpdateIntegrationStatus))
}

func (s *Store) DeleteIntegration(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteIntegration != nil {
		s.calls[DeleteIntegration]++
		return s.OnDeleteIntegration(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteIntegration))
}

//===========================================================================
// MCPPromptStore
//===========================================================================

const (
	ListMCPPrompts    = "ListMCPPrompts"
	CreateMCPPrompt   = "CreateMCPPrompt"
	RetrieveMCPPrompt = "RetrieveMCPPrompt"
	UpdateMCPPrompt   = "UpdateMCPPrompt"
	DeleteMCPPrompt   = "DeleteMCPPrompt"
)

func (s *Store) ListMCPPrompts(filter filter.ListFilter) (tidal.Cursor[*models.MCPPrompt], error) {
	if s.OnListMCPPrompts != nil {
		s.calls[ListMCPPrompts]++
		return s.OnListMCPPrompts(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListMCPPrompts))
}

func (s *Store) CreateMCPPrompt(prompt *models.MCPPrompt) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateMCPPrompt != nil {
		s.calls[CreateMCPPrompt]++
		return s.OnCreateMCPPrompt(prompt)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateMCPPrompt))
}

func (s *Store) RetrieveMCPPrompt(id ulid.ULID) (*models.MCPPrompt, error) {
	if s.OnRetrieveMCPPrompt != nil {
		s.calls[RetrieveMCPPrompt]++
		return s.OnRetrieveMCPPrompt(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveMCPPrompt))
}

func (s *Store) UpdateMCPPrompt(prompt *models.MCPPrompt) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateMCPPrompt != nil {
		s.calls[UpdateMCPPrompt]++
		return s.OnUpdateMCPPrompt(prompt)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateMCPPrompt))
}

func (s *Store) DeleteMCPPrompt(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteMCPPrompt != nil {
		s.calls[DeleteMCPPrompt]++
		return s.OnDeleteMCPPrompt(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteMCPPrompt))
}

//===========================================================================
// MCPResourceStore
//===========================================================================

const (
	ListMCPResources    = "ListMCPResources"
	CreateMCPResource   = "CreateMCPResource"
	RetrieveMCPResource = "RetrieveMCPResource"
	UpdateMCPResource   = "UpdateMCPResource"
	DeleteMCPResource   = "DeleteMCPResource"
)

func (s *Store) ListMCPResources(filter filter.ListFilter) (tidal.Cursor[*models.MCPResource], error) {
	if s.OnListMCPResources != nil {
		s.calls[ListMCPResources]++
		return s.OnListMCPResources(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListMCPResources))
}

func (s *Store) CreateMCPResource(resource *models.MCPResource) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateMCPResource != nil {
		s.calls[CreateMCPResource]++
		return s.OnCreateMCPResource(resource)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateMCPResource))
}

func (s *Store) RetrieveMCPResource(id ulid.ULID) (*models.MCPResource, error) {
	if s.OnRetrieveMCPResource != nil {
		s.calls[RetrieveMCPResource]++
		return s.OnRetrieveMCPResource(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveMCPResource))
}

func (s *Store) UpdateMCPResource(resource *models.MCPResource) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateMCPResource != nil {
		s.calls[UpdateMCPResource]++
		return s.OnUpdateMCPResource(resource)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateMCPResource))
}

func (s *Store) DeleteMCPResource(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteMCPResource != nil {
		s.calls[DeleteMCPResource]++
		return s.OnDeleteMCPResource(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteMCPResource))
}

//===========================================================================
// MCPToolStore
//===========================================================================

const (
	ListMCPTools    = "ListMCPTools"
	CreateMCPTool   = "CreateMCPTool"
	RetrieveMCPTool = "RetrieveMCPTool"
	UpdateMCPTool   = "UpdateMCPTool"
	DeleteMCPTool   = "DeleteMCPTool"
)

func (s *Store) ListMCPTools(filter filter.ListFilter) (tidal.Cursor[*models.MCPTool], error) {
	if s.OnListMCPTools != nil {
		s.calls[ListMCPTools]++
		return s.OnListMCPTools(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListMCPTools))
}

func (s *Store) CreateMCPTool(tool *models.MCPTool) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateMCPTool != nil {
		s.calls[CreateMCPTool]++
		return s.OnCreateMCPTool(tool)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateMCPTool))
}

func (s *Store) RetrieveMCPTool(id ulid.ULID) (*models.MCPTool, error) {
	if s.OnRetrieveMCPTool != nil {
		s.calls[RetrieveMCPTool]++
		return s.OnRetrieveMCPTool(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveMCPTool))
}

func (s *Store) UpdateMCPTool(tool *models.MCPTool) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateMCPTool != nil {
		s.calls[UpdateMCPTool]++
		return s.OnUpdateMCPTool(tool)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateMCPTool))
}

func (s *Store) DeleteMCPTool(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteMCPTool != nil {
		s.calls[DeleteMCPTool]++
		return s.OnDeleteMCPTool(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteMCPTool))
}

//===========================================================================
// MediaStore
//===========================================================================

const (
	ListMedia     = "ListMedia"
	CreateMedia   = "CreateMedia"
	RetrieveMedia = "RetrieveMedia"
	UpdateMedia   = "UpdateMedia"
	DeleteMedia   = "DeleteMedia"
)

func (s *Store) ListMedia(filter filter.ListFilter) (tidal.Cursor[*models.Media], error) {
	if s.OnListMedia != nil {
		s.calls[ListMedia]++
		return s.OnListMedia(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListMedia))
}

func (s *Store) CreateMedia(m *models.Media) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateMedia != nil {
		s.calls[CreateMedia]++
		return s.OnCreateMedia(m)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateMedia))
}

func (s *Store) RetrieveMedia(id ulid.ULID) (*models.Media, error) {
	if s.OnRetrieveMedia != nil {
		s.calls[RetrieveMedia]++
		return s.OnRetrieveMedia(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveMedia))
}

func (s *Store) UpdateMedia(m *models.Media) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateMedia != nil {
		s.calls[UpdateMedia]++
		return s.OnUpdateMedia(m)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateMedia))
}

func (s *Store) DeleteMedia(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteMedia != nil {
		s.calls[DeleteMedia]++
		return s.OnDeleteMedia(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteMedia))
}

//===========================================================================
// MetricStore
//===========================================================================

const (
	ListMetrics              = "ListMetrics"
	CreateMetric             = "CreateMetric"
	RetrieveMetric           = "RetrieveMetric"
	RetrieveMetricByTaskSlug = "RetrieveMetricByTaskSlug"
	UpdateMetric             = "UpdateMetric"
	DeleteMetric             = "DeleteMetric"
)

func (s *Store) ListMetrics(filter filter.ListFilter) (tidal.Cursor[*models.Metric], error) {
	if s.OnListMetrics != nil {
		s.calls[ListMetrics]++
		return s.OnListMetrics(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListMetrics))
}

func (s *Store) CreateMetric(metric *models.Metric) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateMetric != nil {
		s.calls[CreateMetric]++
		return s.OnCreateMetric(metric)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateMetric))
}

func (s *Store) RetrieveMetric(id ulid.ULID) (*models.Metric, error) {
	if s.OnRetrieveMetric != nil {
		s.calls[RetrieveMetric]++
		return s.OnRetrieveMetric(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveMetric))
}

func (s *Store) RetrieveMetricByTaskSlug(taskID ulid.ULID, slug string) (*models.Metric, error) {
	if s.OnRetrieveMetricByTaskSlug != nil {
		s.calls[RetrieveMetricByTaskSlug]++
		return s.OnRetrieveMetricByTaskSlug(taskID, slug)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveMetricByTaskSlug))
}

func (s *Store) UpdateMetric(metric *models.Metric) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateMetric != nil {
		s.calls[UpdateMetric]++
		return s.OnUpdateMetric(metric)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateMetric))
}

func (s *Store) DeleteMetric(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteMetric != nil {
		s.calls[DeleteMetric]++
		return s.OnDeleteMetric(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteMetric))
}

//===========================================================================
// NotificationStore
//===========================================================================

const (
	ListNotifications  = "ListNotifications"
	CreateNotification = "CreateNotification"
	RetrieveNotification          = "RetrieveNotification"
	UpdateNotification            = "UpdateNotification"
	DeleteNotification            = "DeleteNotification"
)

func (s *Store) ListNotifications(filter filter.ListFilter) (tidal.Cursor[*models.Notification], error) {
	if s.OnListNotifications != nil {
		s.calls[ListNotifications]++
		return s.OnListNotifications(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListNotifications))
}

func (s *Store) CreateNotification(notification *models.Notification) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateNotification != nil {
		s.calls[CreateNotification]++
		return s.OnCreateNotification(notification)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateNotification))
}

func (s *Store) RetrieveNotification(id ulid.ULID) (*models.Notification, error) {
	if s.OnRetrieveNotification != nil {
		s.calls[RetrieveNotification]++
		return s.OnRetrieveNotification(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveNotification))
}

func (s *Store) UpdateNotification(notification *models.Notification) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateNotification != nil {
		s.calls[UpdateNotification]++
		return s.OnUpdateNotification(notification)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateNotification))
}

func (s *Store) DeleteNotification(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteNotification != nil {
		s.calls[DeleteNotification]++
		return s.OnDeleteNotification(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteNotification))
}

//===========================================================================
// LicenseStore
//===========================================================================

const (
	ListLicenses    = "ListLicenses"
	CreateLicense   = "CreateLicense"
	RetrieveLicense = "RetrieveLicense"
	UpdateLicense   = "UpdateLicense"
	DeleteLicense   = "DeleteLicense"
)

func (s *Store) ListLicenses(filter filter.ListFilter) (tidal.Cursor[*models.License], error) {
	if s.OnListLicenses != nil {
		s.calls[ListLicenses]++
		return s.OnListLicenses(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListLicenses))
}

func (s *Store) CreateLicense(license *models.License) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateLicense != nil {
		s.calls[CreateLicense]++
		return s.OnCreateLicense(license)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateLicense))
}

func (s *Store) RetrieveLicense(id ulid.ULID) (*models.License, error) {
	if s.OnRetrieveLicense != nil {
		s.calls[RetrieveLicense]++
		return s.OnRetrieveLicense(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveLicense))
}

func (s *Store) UpdateLicense(license *models.License) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateLicense != nil {
		s.calls[UpdateLicense]++
		return s.OnUpdateLicense(license)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateLicense))
}

func (s *Store) DeleteLicense(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteLicense != nil {
		s.calls[DeleteLicense]++
		return s.OnDeleteLicense(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteLicense))
}

//===========================================================================
// ModelStore
//===========================================================================

const (
	ListModels    = "ListModels"
	CreateModel   = "CreateModel"
	RetrieveModel = "RetrieveModel"
	UpdateModel   = "UpdateModel"
	DeleteModel   = "DeleteModel"
)

func (s *Store) ListModels(filter filter.ListFilter) (tidal.Cursor[*models.Model], error) {
	if s.OnListModels != nil {
		s.calls[ListModels]++
		return s.OnListModels(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListModels))
}

func (s *Store) CreateModel(model *models.Model) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateModel != nil {
		s.calls[CreateModel]++
		return s.OnCreateModel(model)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateModel))
}

func (s *Store) RetrieveModel(id ulid.ULID) (*models.Model, error) {
	if s.OnRetrieveModel != nil {
		s.calls[RetrieveModel]++
		return s.OnRetrieveModel(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveModel))
}

func (s *Store) UpdateModel(model *models.Model) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateModel != nil {
		s.calls[UpdateModel]++
		return s.OnUpdateModel(model)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateModel))
}

func (s *Store) DeleteModel(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteModel != nil {
		s.calls[DeleteModel]++
		return s.OnDeleteModel(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteModel))
}

//===========================================================================
// ProviderStore
//===========================================================================

const (
	ListProviders    = "ListProviders"
	CreateProvider   = "CreateProvider"
	RetrieveProvider = "RetrieveProvider"
	UpdateProvider   = "UpdateProvider"
	DeleteProvider   = "DeleteProvider"
)

func (s *Store) ListProviders(filter filter.ListFilter) (tidal.Cursor[*models.Provider], error) {
	if s.OnListProviders != nil {
		s.calls[ListProviders]++
		return s.OnListProviders(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListProviders))
}

func (s *Store) CreateProvider(provider *models.Provider) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateProvider != nil {
		s.calls[CreateProvider]++
		return s.OnCreateProvider(provider)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateProvider))
}

func (s *Store) RetrieveProvider(id ulid.ULID) (*models.Provider, error) {
	if s.OnRetrieveProvider != nil {
		s.calls[RetrieveProvider]++
		return s.OnRetrieveProvider(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveProvider))
}

func (s *Store) UpdateProvider(provider *models.Provider) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateProvider != nil {
		s.calls[UpdateProvider]++
		return s.OnUpdateProvider(provider)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateProvider))
}

func (s *Store) DeleteProvider(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteProvider != nil {
		s.calls[DeleteProvider]++
		return s.OnDeleteProvider(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteProvider))
}

//===========================================================================
// ReviewStore
//===========================================================================

const (
	ListReviews    = "ListReviews"
	CreateReview   = "CreateReview"
	RetrieveReview = "RetrieveReview"
	UpdateReview   = "UpdateReview"
	DeleteReview   = "DeleteReview"
)

func (s *Store) ListReviews(filter filter.ListFilter) (tidal.Cursor[*models.Review], error) {
	if s.OnListReviews != nil {
		s.calls[ListReviews]++
		return s.OnListReviews(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListReviews))
}

func (s *Store) CreateReview(review *models.Review) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateReview != nil {
		s.calls[CreateReview]++
		return s.OnCreateReview(review)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateReview))
}

func (s *Store) RetrieveReview(id ulid.ULID) (*models.Review, error) {
	if s.OnRetrieveReview != nil {
		s.calls[RetrieveReview]++
		return s.OnRetrieveReview(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveReview))
}

func (s *Store) UpdateReview(review *models.Review) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateReview != nil {
		s.calls[UpdateReview]++
		return s.OnUpdateReview(review)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateReview))
}

func (s *Store) DeleteReview(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteReview != nil {
		s.calls[DeleteReview]++
		return s.OnDeleteReview(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteReview))
}

//===========================================================================
// TaskStore
//===========================================================================

const (
	ListTasks                = "ListTasks"
	CreateTask               = "CreateTask"
	TaskExists               = "TaskExists"
	RetrieveTask             = "RetrieveTask"
	UpdateTask               = "UpdateTask"
	DeleteTask               = "DeleteTask"
	VerifyAndUpdateTaskState = "VerifyAndUpdateTaskState"
)

func (s *Store) ListTasks(filter filter.ListFilter) (tidal.Cursor[*models.Task], error) {
	if s.OnListTasks != nil {
		s.calls[ListTasks]++
		return s.OnListTasks(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListTasks))
}

func (s *Store) CreateTask(task *models.Task) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateTask != nil {
		s.calls[CreateTask]++
		return s.OnCreateTask(task)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateTask))
}

func (s *Store) TaskExists(arg sql.NamedArg) (ulid.ULID, error) {
	if s.OnTaskExists != nil {
		s.calls[TaskExists]++
		return s.OnTaskExists(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", TaskExists))
}

func (s *Store) RetrieveTask(arg sql.NamedArg) (*models.Task, error) {
	if s.OnRetrieveTask != nil {
		s.calls[RetrieveTask]++
		return s.OnRetrieveTask(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveTask))
}

func (s *Store) UpdateTask(task *models.Task) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateTask != nil {
		s.calls[UpdateTask]++
		return s.OnUpdateTask(task)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateTask))
}

func (s *Store) DeleteTask(arg sql.NamedArg) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteTask != nil {
		s.calls[DeleteTask]++
		return s.OnDeleteTask(arg)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteTask))
}

func (s *Store) VerifyAndUpdateTaskState(taskID ulid.ULID) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnVerifyAndUpdateTaskState != nil {
		s.calls[VerifyAndUpdateTaskState]++
		return s.OnVerifyAndUpdateTaskState(taskID)
	}
	panic(errors.Fmt("%s callback is not mocked", VerifyAndUpdateTaskState))
}

//===========================================================================
// TaskVersionStore
//===========================================================================

const (
	ListTaskVersions    = "ListTaskVersions"
	CreateTaskVersion   = "CreateTaskVersion"
	RetrieveTaskVersion = "RetrieveTaskVersion"
	UpdateTaskVersion   = "UpdateTaskVersion"
	DeleteTaskVersion   = "DeleteTaskVersion"
)

func (s *Store) ListTaskVersions(filter filter.ListFilter) (tidal.Cursor[*models.TaskVersion], error) {
	if s.OnListTaskVersions != nil {
		s.calls[ListTaskVersions]++
		return s.OnListTaskVersions(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListTaskVersions))
}

func (s *Store) CreateTaskVersion(taskVersion *models.TaskVersion) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateTaskVersion != nil {
		s.calls[CreateTaskVersion]++
		return s.OnCreateTaskVersion(taskVersion)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateTaskVersion))
}

func (s *Store) RetrieveTaskVersion(id ulid.ULID) (*models.TaskVersion, error) {
	if s.OnRetrieveTaskVersion != nil {
		s.calls[RetrieveTaskVersion]++
		return s.OnRetrieveTaskVersion(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveTaskVersion))
}

func (s *Store) UpdateTaskVersion(taskVersion *models.TaskVersion) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateTaskVersion != nil {
		s.calls[UpdateTaskVersion]++
		return s.OnUpdateTaskVersion(taskVersion)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateTaskVersion))
}

func (s *Store) DeleteTaskVersion(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteTaskVersion != nil {
		s.calls[DeleteTaskVersion]++
		return s.OnDeleteTaskVersion(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteTaskVersion))
}

//===========================================================================
// TestCaseStore
//===========================================================================

const (
	ListTestCases    = "ListTestCases"
	CreateTestCase   = "CreateTestCase"
	RetrieveTestCase = "RetrieveTestCase"
	UpdateTestCase   = "UpdateTestCase"
	DeleteTestCase   = "DeleteTestCase"
)

func (s *Store) ListTestCases(filter filter.ListFilter) (tidal.Cursor[*models.TestCase], error) {
	if s.OnListTestCases != nil {
		s.calls[ListTestCases]++
		return s.OnListTestCases(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListTestCases))
}

func (s *Store) CreateTestCase(testCase *models.TestCase) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateTestCase != nil {
		s.calls[CreateTestCase]++
		return s.OnCreateTestCase(testCase)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateTestCase))
}

func (s *Store) RetrieveTestCase(id ulid.ULID) (*models.TestCase, error) {
	if s.OnRetrieveTestCase != nil {
		s.calls[RetrieveTestCase]++
		return s.OnRetrieveTestCase(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveTestCase))
}

func (s *Store) UpdateTestCase(testCase *models.TestCase) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateTestCase != nil {
		s.calls[UpdateTestCase]++
		return s.OnUpdateTestCase(testCase)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateTestCase))
}

func (s *Store) DeleteTestCase(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteTestCase != nil {
		s.calls[DeleteTestCase]++
		return s.OnDeleteTestCase(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteTestCase))
}

//===========================================================================
// TestCaseVersionStore
//===========================================================================

const (
	ListTestCaseVersions    = "ListTestCaseVersions"
	CreateTestCaseVersion   = "CreateTestCaseVersion"
	RetrieveTestCaseVersion = "RetrieveTestCaseVersion"
	UpdateTestCaseVersion   = "UpdateTestCaseVersion"
	DeleteTestCaseVersion   = "DeleteTestCaseVersion"
)

func (s *Store) ListTestCaseVersions(filter filter.ListFilter) (tidal.Cursor[*models.TestCaseVersion], error) {
	if s.OnListTestCaseVersions != nil {
		s.calls[ListTestCaseVersions]++
		return s.OnListTestCaseVersions(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListTestCaseVersions))
}

func (s *Store) CreateTestCaseVersion(testCaseVersion *models.TestCaseVersion) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateTestCaseVersion != nil {
		s.calls[CreateTestCaseVersion]++
		return s.OnCreateTestCaseVersion(testCaseVersion)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateTestCaseVersion))
}

func (s *Store) RetrieveTestCaseVersion(id ulid.ULID) (*models.TestCaseVersion, error) {
	if s.OnRetrieveTestCaseVersion != nil {
		s.calls[RetrieveTestCaseVersion]++
		return s.OnRetrieveTestCaseVersion(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveTestCaseVersion))
}

func (s *Store) UpdateTestCaseVersion(testCaseVersion *models.TestCaseVersion) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateTestCaseVersion != nil {
		s.calls[UpdateTestCaseVersion]++
		return s.OnUpdateTestCaseVersion(testCaseVersion)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateTestCaseVersion))
}

func (s *Store) DeleteTestCaseVersion(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteTestCaseVersion != nil {
		s.calls[DeleteTestCaseVersion]++
		return s.OnDeleteTestCaseVersion(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteTestCaseVersion))
}

//===========================================================================
// SchemaStore
//===========================================================================

const (
	ListSchemas    = "ListSchemas"
	CreateSchema   = "CreateSchema"
	RetrieveSchema = "RetrieveSchema"
	UpdateSchema   = "UpdateSchema"
	DeleteSchema   = "DeleteSchema"
)

func (s *Store) ListSchemas(filter filter.ListFilter) (tidal.Cursor[*models.Schema], error) {
	if s.OnListSchemas != nil {
		s.calls[ListSchemas]++
		return s.OnListSchemas(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListSchemas))
}

func (s *Store) CreateSchema(schema *models.Schema) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateSchema != nil {
		s.calls[CreateSchema]++
		return s.OnCreateSchema(schema)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateSchema))
}

func (s *Store) RetrieveSchema(id ulid.ULID) (*models.Schema, error) {
	if s.OnRetrieveSchema != nil {
		s.calls[RetrieveSchema]++
		return s.OnRetrieveSchema(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveSchema))
}

func (s *Store) UpdateSchema(schema *models.Schema) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateSchema != nil {
		s.calls[UpdateSchema]++
		return s.OnUpdateSchema(schema)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateSchema))
}

func (s *Store) DeleteSchema(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteSchema != nil {
		s.calls[DeleteSchema]++
		return s.OnDeleteSchema(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteSchema))
}

//===========================================================================
// UsageStore
//===========================================================================

const (
	ListUsages    = "ListUsages"
	CreateUsage   = "CreateUsage"
	RetrieveUsage = "RetrieveUsage"
	UpdateUsage   = "UpdateUsage"
	DeleteUsage   = "DeleteUsage"
)

func (s *Store) ListUsages(filter filter.ListFilter) (tidal.Cursor[*models.Usage], error) {
	if s.OnListUsages != nil {
		s.calls[ListUsages]++
		return s.OnListUsages(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListUsages))
}

func (s *Store) CreateUsage(usage *models.Usage) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateUsage != nil {
		s.calls[CreateUsage]++
		return s.OnCreateUsage(usage)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateUsage))
}

func (s *Store) RetrieveUsage(id ulid.ULID) (*models.Usage, error) {
	if s.OnRetrieveUsage != nil {
		s.calls[RetrieveUsage]++
		return s.OnRetrieveUsage(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveUsage))
}

func (s *Store) UpdateUsage(usage *models.Usage) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateUsage != nil {
		s.calls[UpdateUsage]++
		return s.OnUpdateUsage(usage)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateUsage))
}

func (s *Store) DeleteUsage(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteUsage != nil {
		s.calls[DeleteUsage]++
		return s.OnDeleteUsage(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteUsage))
}

//===========================================================================
// UserStore
//===========================================================================

const (
	ListUsers    = "ListUsers"
	CreateUser   = "CreateUser"
	RetrieveUser = "RetrieveUser"
	UpdateUser   = "UpdateUser"
	DeleteUser   = "DeleteUser"
)

func (s *Store) ListUsers(filter filter.ListFilter) (tidal.Cursor[*models.User], error) {
	if s.OnListUsers != nil {
		s.calls[ListUsers]++
		return s.OnListUsers(filter)
	}
	panic(errors.Fmt("%s callback is not mocked", ListUsers))
}

func (s *Store) CreateUser(user *models.User) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnCreateUser != nil {
		s.calls[CreateUser]++
		return s.OnCreateUser(user)
	}
	panic(errors.Fmt("%s callback is not mocked", CreateUser))
}

func (s *Store) RetrieveUser(id ulid.ULID) (*models.User, error) {
	if s.OnRetrieveUser != nil {
		s.calls[RetrieveUser]++
		return s.OnRetrieveUser(id)
	}
	panic(errors.Fmt("%s callback is not mocked", RetrieveUser))
}

func (s *Store) UpdateUser(user *models.User) error {
	if err := s.assertWritable(); err != nil {
		return err
	}
	if s.OnUpdateUser != nil {
		s.calls[UpdateUser]++
		return s.OnUpdateUser(user)
	}
	panic(errors.Fmt("%s callback is not mocked", UpdateUser))
}

func (s *Store) DeleteUser(id ulid.ULID) (sql.Result, error) {
	if err := s.assertWritable(); err != nil {
		return nil, err
	}
	if s.OnDeleteUser != nil {
		s.calls[DeleteUser]++
		return s.OnDeleteUser(id)
	}
	panic(errors.Fmt("%s callback is not mocked", DeleteUser))
}
