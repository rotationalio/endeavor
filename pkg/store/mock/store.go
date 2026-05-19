package mock

import (
	"context"
	"database/sql"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/dsn"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
)

// ############################################################################
// # Store type (callback fields; implements [store.Store])
// ############################################################################

// Store is a test double for the data store: each method requires a matching
// "On" hook, or the call panics. See the package comment for how to open the
// mock, wire hooks safely, and a runnable example.
type Store struct {
	// callbackMu makes [Store.Reset], direct callback wiring from tests, and
	// concurrent [Store] method invocations (including from background workers)
	// safe relative to the On* function fields. Read paths take the read lock
	// long enough to copy a func value; the invocation runs without the lock
	// 	held so re-entrancy is not blocked.
	callbackMu sync.RWMutex
	// callsMu protects the call-count map; it is separate from [callbackMu] so
	// we can record an API hit without serializing on the callback fields.
	callsMu sync.Mutex

	calls    map[string]int
	readonly bool

	//===========================================================================
	// Store core
	//===========================================================================
	OnClose func() error
	OnBegin func(context.Context, *sql.TxOptions) (txn.Txn, error)

	//===========================================================================
	// LLMStore
	//===========================================================================
	OnListLLMs    func(context.Context, *models.ULIDCursor) (*models.LLMPage, error)
	OnCreateLLM   func(context.Context, *models.LLM) error
	OnRetrieveLLM func(context.Context, any) (*models.LLM, error)
	OnUpdateLLM   func(context.Context, *models.LLM) error
	OnDeleteLLM   func(context.Context, ulid.ULID) error

	//===========================================================================
	// AgentStore
	//===========================================================================
	OnListAgents    func(context.Context, *models.ULIDCursor) (*models.AgentPage, error)
	OnCreateAgent   func(context.Context, *models.Agent) error
	OnAgentExists   func(context.Context, any) (ulid.ULID, error)
	OnRetrieveAgent func(context.Context, any) (*models.Agent, error)
	OnUpdateAgent   func(context.Context, *models.Agent) error
	OnDeleteAgent   func(context.Context, ulid.ULID) error

	//===========================================================================
	// TaskStore
	//===========================================================================
	OnListTasks               func(ctx context.Context, agentID ulid.ULID, page *models.ULIDCursor) (*models.TaskPage, error)
	OnCreateTask              func(context.Context, *models.Task) error
	OnCreateCompassAgentTasks func(context.Context, []*models.Task) ([]*models.Task, error)
	OnTaskExists              func(context.Context, any) (ulid.ULID, error)
	OnRetrieveTask            func(context.Context, any) (*models.Task, error)
	OnUpdateTask              func(context.Context, *models.Task) error
	OnDeleteTask              func(context.Context, ulid.ULID) error

	//===========================================================================
	// MetricStore
	//===========================================================================
	OnListMetrics    func(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error)
	OnCreateMetric   func(context.Context, *models.Metric) error
	OnRetrieveMetric func(context.Context, ulid.ULID) (*models.Metric, error)
	OnUpdateMetric   func(context.Context, *models.Metric) error
	OnDeleteMetric   func(context.Context, ulid.ULID) error

	//===========================================================================
	// TestCaseStore
	//===========================================================================
	OnListTestCases          func(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error)
	OnCreateTestCase         func(context.Context, *models.TestCase) error
	OnCreateCompassTestCases func(context.Context, []*models.TestCase) ([]*models.TestCase, error)
	OnRetrieveTestCase       func(context.Context, ulid.ULID) (*models.TestCase, error)
	OnUpdateTestCase         func(context.Context, *models.TestCase) error
	OnDeleteTestCase         func(context.Context, ulid.ULID) error

	//===========================================================================
	// ExperimentStore
	//===========================================================================
	OnListExperiments    func(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error)
	OnCreateExperiment   func(context.Context, *models.Experiment) error
	OnExperimentExists   func(context.Context, any) (ulid.ULID, error)
	OnRetrieveExperiment func(context.Context, any) (*models.Experiment, error)
	OnUpdateExperiment   func(context.Context, *models.Experiment) error
	OnDeleteExperiment   func(context.Context, ulid.ULID) error

	//===========================================================================
	// RunStore
	//===========================================================================
	OnListRuns        func(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error)
	OnCreateRun       func(context.Context, *models.Run) error
	OnRetrieveRun     func(context.Context, ulid.ULID) (*models.Run, error)
	OnUpdateRun       func(context.Context, *models.Run) error
	OnDeleteRun       func(context.Context, ulid.ULID) error
	OnListRunTasks    func(ctx context.Context, runID ulid.ULID) ([]*models.RunTask, error)
	OnCreateRunTask   func(ctx context.Context, in *models.RunTask) error
	OnRetrieveRunTask func(ctx context.Context, runID, testCaseID ulid.ULID) (*models.RunTask, error)
	OnLookupRunTask   func(ctx context.Context, generationID ulid.ULID) (*models.RunTask, error)
	OnUpdateRunTask   func(ctx context.Context, in *models.RunTask) error
	OnDeleteRunTask   func(ctx context.Context, runID, testCaseID ulid.ULID) error

	//===========================================================================
	// GenerationStore
	//===========================================================================
	OnListGenerations    func(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.GenerationPage, error)
	OnCreateGeneration   func(context.Context, *models.Generation) error
	OnRetrieveGeneration func(context.Context, ulid.ULID) (*models.Generation, error)
	OnUpdateGeneration   func(context.Context, *models.Generation) error
	OnDeleteGeneration   func(context.Context, ulid.ULID) error

	//===========================================================================
	// ReviewStore
	//===========================================================================
	OnListReviews        func(ctx context.Context, page *models.ReviewCursor) (*models.ReviewPage, error)
	OnCreateReview       func(context.Context, *models.Review) error
	OnRetrieveReview     func(context.Context, ulid.ULID) (*models.Review, error)
	OnLookupReview       func(ctx context.Context, experimentID, userID ulid.ULID) (*models.Review, error)
	OnUpdateReview       func(context.Context, *models.Review) error
	OnUpdateReviewCounts func(ctx context.Context, reviewID ulid.ULID) error
	OnDeleteReview       func(context.Context, ulid.ULID) error

	//===========================================================================
	// FeedbackStore
	//===========================================================================
	OnListFeedback       func(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error)
	OnCreateFeedback     func(context.Context, *models.Feedback) error
	OnRetrieveFeedback   func(context.Context, ulid.ULID) (*models.Feedback, error)
	OnGenerationFeedback func(ctx context.Context, generationID, userID ulid.ULID) (*models.Feedback, error)
	OnUpdateFeedback     func(context.Context, *models.Feedback) error
	OnDeleteFeedback     func(context.Context, ulid.ULID) error

	//===========================================================================
	// CommentStore
	//===========================================================================
	OnListComments      func(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (*models.CommentPage, error)
	OnCreateComment     func(ctx context.Context, comment *models.Comment) error
	OnRetrieveComment   func(context.Context, ulid.ULID) (*models.Comment, error)
	OnUpdateComment     func(ctx context.Context, comment *models.Comment) error
	OnDeleteComment     func(context.Context, ulid.ULID) error
	OnDeleteAllComments func(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType) error

	//===========================================================================
	// UserStore
	//===========================================================================
	OnListUsers                             func(ctx context.Context, page *models.ULIDCursor) (*models.UserPage, error)
	OnCreateUser                            func(context.Context, *models.User) error
	OnUpdateUser                            func(context.Context, *models.User) error
	OnRetrieveUser                          func(context.Context, ulid.ULID) (*models.User, error)
	OnDeleteUser                            func(context.Context, ulid.ULID) error
	OnListUsersExcludingExperimentReviewers func(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.UserPage, error)

	//===========================================================================
	// IntegrationStore
	//===========================================================================
	OnListIntegrations              func(ctx context.Context, page *models.ULIDCursor) (*models.IntegrationsPage, error)
	OnCreateIntegration             func(context.Context, *models.Integration) error
	OnRetrieveIntegration           func(ctx context.Context, id ulid.ULID) (*models.Integration, error)
	OnUpdateIntegration             func(ctx context.Context, u *models.Integration) error
	OnUpdateIntegrationStatus       func(ctx context.Context, id ulid.ULID, status enum.IntegrationStatus) error
	OnAtomicUpdateIntegrationStatus func(ctx context.Context, id ulid.ULID, expect, next enum.IntegrationStatus) error
	OnDeleteIntegration             func(context.Context, ulid.ULID) error

	//===========================================================================
	// MCPPromptStore
	//===========================================================================
	OnListMCPPrompts    func(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPPromptPage, error)
	OnCreateMCPPrompt   func(context.Context, *models.MCPPrompt) error
	OnRetrieveMCPPrompt func(context.Context, ulid.ULID) (*models.MCPPrompt, error)
	OnUpdateMCPPrompt   func(context.Context, *models.MCPPrompt) error
	OnDeleteMCPPrompt   func(context.Context, ulid.ULID) error

	//===========================================================================
	// MCPResourceStore
	//===========================================================================
	OnListMCPResources    func(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPResourcePage, error)
	OnCreateMCPResource   func(context.Context, *models.MCPResource) error
	OnRetrieveMCPResource func(context.Context, ulid.ULID) (*models.MCPResource, error)
	OnUpdateMCPResource   func(context.Context, *models.MCPResource) error
	OnDeleteMCPResource   func(context.Context, ulid.ULID) error

	//===========================================================================
	// MCPToolStore
	//===========================================================================
	OnListMCPTools    func(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPToolPage, error)
	OnCreateMCPTool   func(context.Context, *models.MCPTool) error
	OnRetrieveMCPTool func(context.Context, ulid.ULID) (*models.MCPTool, error)
	OnUpdateMCPTool   func(context.Context, *models.MCPTool) error
	OnDeleteMCPTool   func(context.Context, ulid.ULID) error

	//===========================================================================
	// DashboardSummaryStore
	//===========================================================================
	OnRetrieveMainDashboardSummary func(ctx context.Context, numNewestAgents int) (*models.MainDashboardSummary, error)

	//===========================================================================
	// SetupBannerStore
	//===========================================================================
	OnRetrieveDashboardSetupBannerCounts func(ctx context.Context) (*models.SetupDashboardBannerCounts, error)

	//===========================================================================
	// MediaStore
	//===========================================================================
	OnListMedia     func(ctx context.Context, page *models.MediaCursor) (*models.MediaPage, error)
	OnCreateMedia   func(context.Context, *models.Media) error
	OnRetrieveMedia func(context.Context, ulid.ULID) (*models.Media, error)
	OnUpdateMedia   func(context.Context, *models.Media) error
	OnDeleteMedia   func(context.Context, ulid.ULID) error

	//===========================================================================
	// GrantStore
	//===========================================================================
	OnCreateGrant func(context.Context, *models.Grant) error
	OnRedeemGrant func(context.Context, string) (*models.Redemption, error)

	//===========================================================================
	// NotificationStore
	//===========================================================================
	OnListNotifications    func(ctx context.Context, recipientID ulid.ULID, page *models.ULIDCursor) (*models.NotificationPage, error)
	OnCreateNotification   func(context.Context, *models.Notification) error
	OnRetrieveNotification func(context.Context, ulid.ULID) (*models.Notification, error)
	OnUpdateNotification   func(context.Context, *models.Notification) error
	OnDeleteNotification   func(context.Context, ulid.ULID) error

	//===========================================================================
	// CofferStore
	//===========================================================================
	OnCreateSecret         func(context.Context, *models.CofferSecret) error
	OnReplaceSecret        func(context.Context, string, ulid.ULID, []byte, []byte) error
	OnRetrieveSecret       func(context.Context, string, ulid.ULID) (*models.CofferSecret, error)
	OnDeleteSecret         func(context.Context, string, ulid.ULID) error
	OnCompareAndSwapSecret func(context.Context, string, ulid.ULID, []byte, []byte, []byte) error
	OnListSecrets          func(context.Context, *models.CofferSecretCursor) (*models.CofferSecretPage, error)
	OnCountSecrets         func(context.Context, *models.CofferSecretCursor) (int64, error)
	OnCreateCofferKey      func(context.Context, *models.CofferKey) error
	OnListCofferKeys       func(context.Context) ([]*models.CofferKey, error)
	OnRetrieveCofferKey    func(context.Context, int) (*models.CofferKey, error)
	OnRetireCofferKey      func(context.Context, int, []byte, time.Time) error
}

// ############################################################################
// # Store: constructor
// ############################################################################

// Open returns a [Store] for the "mock" DSN scheme, or a default in-memory
// read-write store if uri is nil.
func Open(uri *dsn.DSN) (*Store, error) {
	if uri != nil && uri.Scheme != dsn.Mock {
		return nil, errors.ErrUnknownScheme
	}

	if uri == nil {
		uri = &dsn.DSN{ReadOnly: false, Scheme: dsn.Mock}
	}

	return &Store{
		calls:    make(map[string]int),
		readonly: uri.ReadOnly,

		// Defaults so server startup (coffer.OpenKeyring) works without wiring
		// every test; override On* when asserting coffer key behavior.
		OnListCofferKeys: func(context.Context) ([]*models.CofferKey, error) {
			return nil, nil
		},
		OnCreateCofferKey: func(context.Context, *models.CofferKey) error {
			return nil
		},
	}, nil
}

// ############################################################################
// # Store: public API (callback control for tests; safe with concurrent work)
// ############################################################################

// PatchCallbacks runs fn while holding the exclusive store lock, so test code
// can [Store.Reset] or assign to On* fields without racing concurrent store
// method calls.
func (s *Store) PatchCallbacks(fn func(*Store)) {
	s.callbackMu.Lock()
	defer s.callbackMu.Unlock()
	fn(s)
}

// WithReset clears all On* fields and the call map, then runs fn, all under
// the same exclusive lock, so test fixtures can replace every callback in one
// step without background tasks observing a half-reset store.
func (s *Store) WithReset(fn func(*Store)) {
	s.PatchCallbacks(func(m *Store) {
		m.resetUnlocked()
		if fn != nil {
			fn(m)
		}
	})
}

// Reset clears all call counts and sets every "On" callback to nil. Prefer
// [WithReset] in tests that run the server and background jobs.
func (s *Store) Reset() {
	s.PatchCallbacks(func(m *Store) { m.resetUnlocked() })
}

// ############################################################################
// # Store: test assertions
// ############################################################################

// AssertCalls fails the test if the mock did not record the given number of
// calls to method. Keys are the [Store] method name, e.g. "ListIntegrations" or
// the [Close] / [Begin] constants.
func (s *Store) AssertCalls(t testing.TB, method string, expected int) {
	t.Helper()
	s.callsMu.Lock()
	defer s.callsMu.Unlock()
	require.Equal(t, expected, s.calls[method], "expected %d calls to %s, got %d", expected, method, s.calls[method])
}

// ############################################################################
// # Store: [io.Closer], [Store.Begin], and call-count keys
// ############################################################################

// Call-count keys for [Store.AssertCalls] and the internal per-method counters.
const (
	Close = "Close"
	Begin = "Begin"
)

// Close implements [io.Close], delegating to [OnClose] when set.
func (s *Store) Close() error {
	s.incCall(Close)
	s.callbackMu.RLock()
	fn := s.OnClose
	s.callbackMu.RUnlock()
	mustOn("OnClose", fn)
	return fn()
}

// Begin implements [store.Store.Begin], delegating to [OnBegin] when set;
// otherwise it returns a [Tx] with per-method "On" hooks.
func (s *Store) Begin(ctx context.Context, opts *sql.TxOptions) (txn.Txn, error) {
	s.incCall(Begin)
	s.callbackMu.RLock()
	onBegin := s.OnBegin
	readonly := s.readonly
	s.callbackMu.RUnlock()
	if onBegin != nil {
		return onBegin(ctx, opts)
	}

	if opts == nil {
		opts = &sql.TxOptions{ReadOnly: readonly}
	} else if readonly && !opts.ReadOnly {
		return nil, errors.ErrReadOnly
	}

	return &Tx{
		opts:  opts,
		calls: make(map[string]int),
	}, nil
}

// ############################################################################
// # Store: unexported helpers
// ############################################################################

// incCall records a single invocation of a [Store] API (method name matches the
// Go method, e.g. "ListLLMs").
func (s *Store) incCall(name string) {
	s.callsMu.Lock()
	defer s.callsMu.Unlock()
	if s.calls == nil {
		s.calls = make(map[string]int)
	}
	s.calls[name]++
}

// takeOn returns a snapshot of a named "On" callback under a read lock, so
// a concurrent [Store.PatchCallbacks] or [Store.Reset] does not race a reader.
func (s *Store) takeOn(field string) any {
	s.callbackMu.RLock()
	defer s.callbackMu.RUnlock()
	return reflect.ValueOf(s).Elem().FieldByName(field).Interface()
}

// resetUnlocked clears the store; the caller must hold s.callbackMu (write lock).
func (s *Store) resetUnlocked() {
	// reset the call counts
	s.callsMu.Lock()
	s.calls = make(map[string]int)
	s.callsMu.Unlock()

	// reset the callbacks using reflection
	v := reflect.ValueOf(s).Elem()
	for _, f := range reflect.VisibleFields(v.Type()) {
		// only reset functions named `OnSomething`
		if strings.HasPrefix(f.Name, "On") && f.Type.Kind() == reflect.Func {
			fv := v.FieldByIndex(f.Index)
			fv.SetZero()
		}
	}
}

// ############################################################################
// # Package: shared helpers (used by [Store] / [Tx] in this package)
// ############################################################################

// mustOn panics with "OnXxx not implemented" when a mock [Store] or [Tx] callback
// is nil, so un-stubbed code paths fail loudly instead of returning zero values.
//
// A nil [func] stored in an [any] is not equal to nil (typed-nil interface); use
// [reflect] for a reliable nil function check.
func mustOn(name string, fn any) {
	if fn == nil {
		panic(name + " not implemented")
	}
	v := reflect.ValueOf(fn)
	if v.Kind() == reflect.Func && v.IsNil() {
		panic(name + " not implemented")
	}
}
