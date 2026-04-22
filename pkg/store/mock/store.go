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
	"go.rtnl.ai/endeavor/pkg/store/dsn"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
)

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

type Store struct {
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
	OnListIntegrations    func(ctx context.Context, page *models.ULIDCursor) (*models.IntegrationsPage, error)
	OnCreateIntegration   func(context.Context, *models.Integration) error
	OnRetrieveIntegration func(ctx context.Context, id ulid.ULID) (*models.Integration, error)
	OnUpdateIntegration   func(ctx context.Context, u *models.Integration) error
	OnDeleteIntegration   func(context.Context, ulid.ULID) error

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
	// NotificationStore
	//===========================================================================
	OnListNotifications    func(ctx context.Context, recipientID ulid.ULID, page *models.ULIDCursor) (*models.NotificationPage, error)
	OnCreateNotification   func(context.Context, *models.Notification) error
	OnRetrieveNotification func(context.Context, ulid.ULID) (*models.Notification, error)
	OnUpdateNotification   func(context.Context, *models.Notification) error
	OnDeleteNotification   func(context.Context, ulid.ULID) error
}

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
	}, nil
}

//===========================================================================
// Mock Helper Methods
//===========================================================================

// Reset all the calls and callbacks in the store.
func (s *Store) Reset() {
	// reset the call counts
	s.calls = nil
	s.calls = make(map[string]int)

	// reset the callbacks using reflection
	v := reflect.ValueOf(s).Elem()
	t := v.Type()
	for _, f := range reflect.VisibleFields(t) {
		// only reset functions named `OnSomething`
		if strings.HasPrefix(f.Name, "On") && f.Type.Kind() == reflect.Func {
			fv := v.FieldByIndex(f.Index)
			fv.SetZero()
		}
	}
}

// Assert that the expected number of calls were made to the given method.
func (s *Store) AssertCalls(t testing.TB, method string, expected int) {
	t.Helper()
	require.Equal(t, expected, s.calls[method], "expected %d calls to %s, got %d", expected, method, s.calls[method])
}

// Method names for the Store interface
const (
	Close = "Close"
	Begin = "Begin"
)

//===========================================================================
// Store Interface Methods
//===========================================================================

func (s *Store) Close() error {
	s.calls[Close]++
	mustOn("OnClose", s.OnClose)
	return s.OnClose()
}

func (s *Store) Begin(ctx context.Context, opts *sql.TxOptions) (txn.Txn, error) {
	s.calls[Begin]++
	if s.OnBegin != nil {
		return s.OnBegin(ctx, opts)
	}

	if opts == nil {
		opts = &sql.TxOptions{ReadOnly: s.readonly}
	} else if s.readonly && !opts.ReadOnly {
		return nil, errors.ErrReadOnly
	}

	return &Tx{
		opts:  opts,
		calls: make(map[string]int),
	}, nil
}
