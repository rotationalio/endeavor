package mock

import (
	"database/sql"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Tx struct {
	opts     *sql.TxOptions
	calls    map[string]int
	commit   bool
	rollback bool

	//===========================================================================
	// Transaction control
	//===========================================================================
	OnCommit   func() error
	OnRollback func() error

	//===========================================================================
	// LLMTxn
	//===========================================================================
	OnListLLMs    func(*models.ULIDCursor) (*models.LLMPage, error)
	OnCreateLLM   func(*models.LLM) error
	OnRetrieveLLM func(any) (*models.LLM, error)
	OnUpdateLLM   func(*models.LLM) error
	OnDeleteLLM   func(ulid.ULID) error

	//===========================================================================
	// AgentTxn
	//===========================================================================
	OnListAgents   func(*models.ULIDCursor) (*models.AgentPage, error)
	OnCreateAgent  func(*models.Agent) error
	OnAgentExists  func(any) (ulid.ULID, error)
	OnSlugifyAgent func(string) (string, error)
	OnRetrieveAgent func(any) (*models.Agent, error)
	OnUpdateAgent  func(*models.Agent) error
	OnDeleteAgent  func(ulid.ULID) error

	//===========================================================================
	// TaskTxn
	//===========================================================================
	OnListTasks  func(agentID ulid.ULID, page *models.ULIDCursor) (*models.TaskPage, error)
	OnCreateTask func(*models.Task) error
	OnTaskExists func(any) (ulid.ULID, error)
	OnSlugifyTask func(title string, agentID ulid.ULID) (string, error)
	OnRetrieveTask func(any) (*models.Task, error)
	OnUpdateTask func(*models.Task) error
	OnDeleteTask func(ulid.ULID) error

	//===========================================================================
	// MetricTxn
	//===========================================================================
	OnListMetrics  func(taskID ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error)
	OnCreateMetric func(*models.Metric) error
	OnRetrieveMetric func(ulid.ULID) (*models.Metric, error)
	OnUpdateMetric func(*models.Metric) error
	OnDeleteMetric func(ulid.ULID) error

	//===========================================================================
	// TestCaseTxn
	//===========================================================================
	OnListTestCases  func(taskID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error)
	OnCreateTestCase func(*models.TestCase) error
	OnRetrieveTestCase func(ulid.ULID) (*models.TestCase, error)
	OnUpdateTestCase func(*models.TestCase) error
	OnDeleteTestCase func(ulid.ULID) error

	//===========================================================================
	// ExperimentTxn
	//===========================================================================
	OnListExperiments  func(taskID ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error)
	OnCreateExperiment func(*models.Experiment) error
	// OnExperimentExists is a mock-only hook (not in [txn.ExperimentTxn]) for tests that work with
	// a [*Tx] that mirrors [store.Store.ExperimentExists].
	OnExperimentExists   func(any) (ulid.ULID, error)
	OnSlugifyExperiment  func(string, ulid.ULID) (string, error)
	OnRetrieveExperiment func(any) (*models.Experiment, error)
	OnUpdateExperiment   func(*models.Experiment) error
	OnDeleteExperiment   func(ulid.ULID) error

	//===========================================================================
	// RunTxn
	//===========================================================================
	OnListRuns    func(experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error)
	OnCreateRun   func(*models.Run) error
	OnRetrieveRun func(ulid.ULID) (*models.Run, error)
	OnUpdateRun   func(*models.Run) error
	OnDeleteRun   func(ulid.ULID) error
	OnListRunTasks func(runID ulid.ULID) ([]*models.RunTask, error)
	OnCreateRunTask func(in *models.RunTask) error
	OnRetrieveRunTask func(runID, testCaseID ulid.ULID) (*models.RunTask, error)
	OnLookupRunTask   func(generationID ulid.ULID) (*models.RunTask, error)
	OnUpdateRunTask  func(in *models.RunTask) error
	OnDeleteRunTask  func(runID, testCaseID ulid.ULID) error

	//===========================================================================
	// GenerationTxn
	//===========================================================================
	OnListGenerations  func(experimentID ulid.ULID, page *models.ULIDCursor) (*models.GenerationPage, error)
	OnCreateGeneration func(*models.Generation) error
	OnRetrieveGeneration func(ulid.ULID) (*models.Generation, error)
	OnUpdateGeneration func(*models.Generation) error
	OnDeleteGeneration func(ulid.ULID) error

	//===========================================================================
	// ReviewTxn
	//===========================================================================
	OnListReviews  func(*models.ReviewCursor) (*models.ReviewPage, error)
	OnCreateReview func(*models.Review) error
	OnRetrieveReview func(ulid.ULID) (*models.Review, error)
	OnLookupReview func(experimentID, userID ulid.ULID) (*models.Review, error)
	OnUpdateReview func(*models.Review) error
	// [txn.ReviewTxn.UpdateReviewCounts]
	OnUpdateReviewCounts func(ulid.ULID) error
	OnDeleteReview func(ulid.ULID) error

	//===========================================================================
	// FeedbackTxn
	//===========================================================================
	OnListFeedback   func(experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error)
	OnCreateFeedback func(*models.Feedback) error
	OnRetrieveFeedback func(ulid.ULID) (*models.Feedback, error)
	OnGenerationFeedback func(generationID, userID ulid.ULID) (*models.Feedback, error)
	OnUpdateFeedback func(*models.Feedback) error
	OnDeleteFeedback func(ulid.ULID) error

	//===========================================================================
	// CommentTxn
	//===========================================================================
	OnListComments    func(objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (*models.CommentPage, error)
	OnCreateComment   func(*models.Comment) error
	OnRetrieveComment func(ulid.ULID) (*models.Comment, error)
	OnUpdateComment   func(*models.Comment) error
	OnDeleteComment   func(ulid.ULID) error
	OnDeleteAllComments func(objectID ulid.ULID, objectType enum.ContentType) error

	//===========================================================================
	// UserTxn
	//===========================================================================
	OnListUsers   func(*models.ULIDCursor) (*models.UserPage, error)
	OnCreateUser  func(*models.User) error
	OnUpdateUser  func(*models.User) error
	OnRetrieveUser func(ulid.ULID) (*models.User, error)
	OnDeleteUser  func(ulid.ULID) error
	OnListUsersExcludingExperimentReviewers func(experimentID ulid.ULID, page *models.ULIDCursor) (*models.UserPage, error)

	//===========================================================================
	// IntegrationTxn
	//===========================================================================
	OnListIntegrations  func(*models.ULIDCursor) (*models.IntegrationsPage, error)
	OnCreateIntegration func(*models.Integration) error
	OnRetrieveIntegration func(ulid.ULID) (*models.Integration, error)
	OnUpdateIntegration func(*models.Integration) error
	OnDeleteIntegration func(ulid.ULID) error

	//===========================================================================
	// MCPPromptTxn
	//===========================================================================
	OnListMCPPrompts  func(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPPromptPage, error)
	OnCreateMCPPrompt func(*models.MCPPrompt) error
	OnRetrieveMCPPrompt func(ulid.ULID) (*models.MCPPrompt, error)
	OnUpdateMCPPrompt func(*models.MCPPrompt) error
	OnDeleteMCPPrompt func(ulid.ULID) error

	//===========================================================================
	// MCPResourceTxn
	//===========================================================================
	OnListMCPResources  func(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPResourcePage, error)
	OnCreateMCPResource func(*models.MCPResource) error
	OnRetrieveMCPResource func(ulid.ULID) (*models.MCPResource, error)
	OnUpdateMCPResource func(*models.MCPResource) error
	OnDeleteMCPResource func(ulid.ULID) error

	//===========================================================================
	// MCPToolTxn
	//===========================================================================
	OnListMCPTools  func(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPToolPage, error)
	OnCreateMCPTool func(*models.MCPTool) error
	OnRetrieveMCPTool func(ulid.ULID) (*models.MCPTool, error)
	OnUpdateMCPTool func(*models.MCPTool) error
	OnDeleteMCPTool func(ulid.ULID) error

	//===========================================================================
	// DashboardSummaryTxn
	//===========================================================================
	OnRetrieveMainDashboardSummary func(numNewestAgents int) (*models.MainDashboardSummary, error)

	//===========================================================================
	// SetupBannerTxn
	//===========================================================================
	OnRetrieveDashboardSetupBannerCounts func() (*models.SetupDashboardBannerCounts, error)

	//===========================================================================
	// MediaTxn
	//===========================================================================
	OnListMedia   func(*models.MediaCursor) (*models.MediaPage, error)
	OnCreateMedia func(*models.Media) error
	OnRetrieveMedia func(ulid.ULID) (*models.Media, error)
	OnUpdateMedia func(*models.Media) error
	OnDeleteMedia func(ulid.ULID) error

	//===========================================================================
	// NotificationTxn
	//===========================================================================
	OnListNotifications  func(recipientID ulid.ULID, page *models.ULIDCursor) (*models.NotificationPage, error)
	OnCreateNotification func(*models.Notification) error
	OnRetrieveNotification func(ulid.ULID) (*models.Notification, error)
	OnUpdateNotification func(*models.Notification) error
	OnDeleteNotification func(ulid.ULID) error
}

// NewTx returns a mock transaction with the given options for test doubles that embed [*Tx].
func NewTx(opts *sql.TxOptions) *Tx {
	if opts == nil {
		opts = &sql.TxOptions{ReadOnly: false, Isolation: sql.LevelReadCommitted}
	}
	return &Tx{opts: opts, calls: make(map[string]int)}
}

// Transaction method names
const (
	Commit   = "Commit"
	Rollback = "Rollback"
)

//===========================================================================
// Mock Helper Methods
//===========================================================================

// Reset all the calls and callbacks in the store.
func (tx *Tx) Reset() {
	// reset the call counts
	tx.calls = nil
	tx.calls = make(map[string]int)

	// reset the callbacks using reflection
	v := reflect.ValueOf(tx).Elem()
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
func (tx *Tx) AssertCalls(t testing.TB, method string, expected int) {
	t.Helper()
	require.Equal(t, expected, tx.calls[method], "expected %d calls to %s, got %d", expected, method, tx.calls[method])
}

// Assert that Commit has been called on the transaction without rollback.
func (tx *Tx) AssertCommit(t testing.TB) {
	t.Helper()
	require.True(t, tx.commit && !tx.rollback, "expected Commit to be called but not Rollback")
}

// Assert that Rollback has been called on the transaction without commit.
func (tx *Tx) AssertRollback(t testing.TB) {
	t.Helper()
	require.True(t, tx.rollback && !tx.commit, "expected Rollback to be called but not Commit")
}

// Assert that Commit has not been called on the transaction.
func (tx *Tx) AssertNoCommit(t testing.TB) {
	t.Helper()
	require.False(t, tx.commit, "did not expect Commit to be called")
}

// Assert that Rollback has not been called on the transaction.
func (tx *Tx) AssertNoRollback(t testing.TB) {
	t.Helper()
	require.False(t, tx.rollback, "did not expect Rollback to be called")
}

// Check is a helper method that determines if the transaction is committed or rolled
// back. If so it returns ErrTxDone no matter the callback. Additionally, if the method
// is writeable and the transaction is read-only, it returns an error. This method also
// increments the call count for the method.
func (tx *Tx) check(method string, writeable bool) error {
	tx.calls[method]++

	if tx.commit || tx.rollback {
		return sql.ErrTxDone
	}

	if tx.opts != nil && tx.opts.ReadOnly && writeable {
		return errors.ErrReadOnly
	}

	return nil
}

//===========================================================================
// Transaction Base Methods
//===========================================================================

func (tx *Tx) Commit() (err error) {
	if err = tx.check(Commit, false); err != nil {
		return err
	}

	if tx.OnCommit != nil {
		err = tx.OnCommit()
	}

	tx.commit = true
	return err
}

func (tx *Tx) Rollback() (err error) {
	if err := tx.check(Rollback, false); err != nil {
		return err
	}

	if tx.OnRollback != nil {
		err = tx.OnRollback()
	}

	tx.rollback = true
	return err
}
