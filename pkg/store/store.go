package store

import (
	"context"
	"database/sql"
	"fmt"
	"io"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/dsn"
)

var (
	ReadOpts  = &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelReadCommitted}
	WriteOpts = &sql.TxOptions{ReadOnly: false, Isolation: sql.LevelReadCommitted}
)

// Open a key-value store with the specified URI.
func Open(databaseURL string) (s Store, err error) {
	var uri *dsn.DSN
	if uri, err = dsn.Parse(databaseURL); err != nil {
		return nil, fmt.Errorf("cannot open store: %w", err)
	}

	switch uri.Provider {
	case dsn.Postgres:
		return postgres.Open(uri)
	case dsn.Mock:
		return mock.Open(uri)
	default:
		return nil, fmt.Errorf("unhandled database scheme %q", uri.Provider)
	}
}

// Store is a high-level interface to access and manipulate data in varying underlying
// data stores. Store methods must be safe for concurrent use by multiple goroutines
// and wrapped in a transaction. For more granular control over multiple operations, use
// the Txn interface, which can be started with the Begin method.
type Store interface {
	Begin(context.Context, *sql.TxOptions) (txn.Txn, error)

	io.Closer
	AgentStore
	CommentStore
	DashboardSummaryStore
	ExperimentStore
	FeedbackStore
	GenerationStore
	GrantStore
	IntegrationStore
	LLMStore
	MCPPromptStore
	MCPResourceStore
	MCPToolStore
	MediaStore
	MetricStore
	NotificationStore
	ReviewStore
	RunStore
	SetupBannerStore
	TaskStore
	TestCaseStore
	UserStore
	CofferStore
}

// LLMStore handles storing and retrieving metadata about available LLMs that can be
// used to execute generations. LLMS can be identified either with their ULID or a
// slug representation of their name.
type LLMStore interface {
	ListLLMs(context.Context, *models.ULIDCursor) (*models.LLMPage, error)
	CreateLLM(context.Context, *models.LLM) error
	RetrieveLLM(context.Context, any) (*models.LLM, error)
	UpdateLLM(context.Context, *models.LLM) error
	DeleteLLM(context.Context, ulid.ULID) error
}

// AgentStore handles storing and retrieving agents from the database backend. Agents
// can be identified either with their ULID or a slug representation of their name.
type AgentStore interface {
	ListAgents(context.Context, *models.ULIDCursor) (*models.AgentPage, error)
	CreateAgent(context.Context, *models.Agent) error
	AgentExists(context.Context, any) (ulid.ULID, error)
	RetrieveAgent(context.Context, any) (*models.Agent, error)
	UpdateAgent(context.Context, *models.Agent) error
	DeleteAgent(context.Context, ulid.ULID) error
}

// TaskStore handles storing and retrieving tasks. Tasks are always associated with an
// agent; and are generally interacted with at a high level from an Agent context.
type TaskStore interface {
	ListTasks(ctx context.Context, agentID ulid.ULID, page *models.ULIDCursor) (*models.TaskPage, error)
	CreateTask(context.Context, *models.Task) error
	CreateCompassAgentTasks(context.Context, []*models.Task) ([]*models.Task, error)
	TaskExists(context.Context, any) (ulid.ULID, error)
	RetrieveTask(context.Context, any) (*models.Task, error)
	UpdateTask(context.Context, *models.Task) error
	DeleteTask(context.Context, ulid.ULID) error
}

// MetricStore handles storing and retrieving metric definitions. Metrics are always
// associated with a task and are generally interacted with at a high level from the
// Task context.
type MetricStore interface {
	ListMetrics(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error)
	CreateMetric(context.Context, *models.Metric) error
	RetrieveMetric(context.Context, ulid.ULID) (*models.Metric, error)
	UpdateMetric(context.Context, *models.Metric) error
	DeleteMetric(context.Context, ulid.ULID) error
}

// TestCaseStore is an interface for storing and retrieving test cases. TestCases are a
// special form of LLM input that is used in experiments to validate the behavior of an
// LLM, prompt, and set of parameters. TestCases are always associated with a task and
// are usually interacted with at a high level from the Task context (though in some
// cases they may be managed independently).
type TestCaseStore interface {
	ListTestCases(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error)
	CreateTestCase(context.Context, *models.TestCase) error
	CreateCompassTestCases(context.Context, []*models.TestCase) ([]*models.TestCase, error)
	RetrieveTestCase(context.Context, ulid.ULID) (*models.TestCase, error)
	UpdateTestCase(context.Context, *models.TestCase) error
	DeleteTestCase(context.Context, ulid.ULID) error
}

// ExperimentStore handles storing and retrieving experiments. Experiments are always
// associated with tasks and are generally interacted at a high level from the Task
// context.
type ExperimentStore interface {
	ListExperiments(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error)
	CreateExperiment(context.Context, *models.Experiment) error
	CreateCompassExperiments(context.Context, []*models.Experiment) ([]*models.Experiment, error)
	ExperimentExists(context.Context, any) (ulid.ULID, error)
	RetrieveExperiment(context.Context, any) (*models.Experiment, error)
	UpdateExperiment(context.Context, *models.Experiment) error
	DeleteExperiment(context.Context, ulid.ULID) error
}

// RunStore handles storing and retrieving runs. Runs are always associated with an
// experiment and are generally interacted at a high level from the Experiment context.
type RunStore interface {
	RunTaskStore
	ListRuns(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error)
	CreateRun(context.Context, *models.Run) error
	RetrieveRun(context.Context, ulid.ULID) (*models.Run, error)
	UpdateRun(context.Context, *models.Run) error
	DeleteRun(context.Context, ulid.ULID) error
}

// RunTaskStore handles storing and retrieving the association of runs to test cases
// and generations as well as the status aggregation of all underlying tasks in the run.
type RunTaskStore interface {
	ListRunTasks(ctx context.Context, runID ulid.ULID) ([]*models.RunTask, error)
	CreateRunTask(context.Context, *models.RunTask) error
	RetrieveRunTask(ctx context.Context, runID, testCaseID ulid.ULID) (*models.RunTask, error)
	LookupRunTask(ctx context.Context, generationID ulid.ULID) (*models.RunTask, error)
	UpdateRunTask(context.Context, *models.RunTask) error
	DeleteRunTask(ctx context.Context, runID, testCaseID ulid.ULID) error
}

// GenerationStore handles storing and retrieving generations created by an LLM,
// including text and images and collects any associated metadata with the generation.
// A generation can be associated with a Run or can be created independently by the user
// as part of a requested task. Because generations are generic, they are treated as a
// standalone resource and are not scoped to a parent resource like Runs or Experiments.
//
// TODO: right now generations are associated with an experiment in the list context;
// we should instead return an iterable that can filter by experiment, task, or run.
type GenerationStore interface {
	ListGenerations(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.GenerationPage, error)
	CreateGeneration(context.Context, *models.Generation) error
	RetrieveGeneration(context.Context, ulid.ULID) (*models.Generation, error)
	UpdateGeneration(context.Context, *models.Generation) error
	DeleteGeneration(context.Context, ulid.ULID) error
}

// CommentStore is an interface for storing and retrieving comments on any object that
// can be commented on. Comments are used for reviews and feedback and can be associated
// with any model (notably generations and experiments).
type CommentStore interface {
	ListComments(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (*models.CommentPage, error)
	CreateComment(ctx context.Context, comment *models.Comment) error
	RetrieveComment(ctx context.Context, commentID ulid.ULID) (*models.Comment, error)
	UpdateComment(ctx context.Context, comment *models.Comment) error
	DeleteComment(ctx context.Context, commentID ulid.ULID) error
	DeleteAllComments(ctx context.Context, objectID ulid.ULID, objectType enum.ContentType) error
}

// ReviewStore handles storing and retrieving reviews on experiments, which define a
// request for a user to perform a review of a set of generations associated with the
// experiment. Reviews are always associated with an experiment and a user and are
// primarily used to keep track of the status of a user's progress on a review.
type ReviewStore interface {
	ListReviews(ctx context.Context, page *models.ReviewCursor) (*models.ReviewPage, error)
	CreateReview(context.Context, *models.Review) error
	RetrieveReview(context.Context, ulid.ULID) (*models.Review, error)
	LookupReview(ctx context.Context, experimentID ulid.ULID, userID ulid.ULID) (*models.Review, error)
	UpdateReview(context.Context, *models.Review) error
	UpdateReviewCounts(context.Context, ulid.ULID) error
	DeleteReview(context.Context, ulid.ULID) error
}

// FeedbackStore is an interface for storing and retrieving feedback. Feedback maps a
// user's responses about the quality of generations to specific metrics defined on the
// experiment. Feedback is always associated with an experiment and is the primary
// aggregation container for all metrics related to the experiment.
type FeedbackStore interface {
	ListFeedback(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error)
	ListEvaluations(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error)
	ListEvaluationsSummary(ctx context.Context, experimentID ulid.ULID) ([]*models.EvaluationsSummary, error)
	CreateFeedback(context.Context, *models.Feedback) error
	RetrieveFeedback(context.Context, ulid.ULID) (*models.Feedback, error)
	GenerationFeedback(ctx context.Context, generationID, userID ulid.ULID) (*models.Feedback, error)
	UpdateFeedback(context.Context, *models.Feedback) error
	DeleteFeedback(context.Context, ulid.ULID) error
}

// UserStore is an interface for storing and retrieving users. Users are cached records
// from Quarterdeck used to associate feedback and reviews with specific user info.
type UserStore interface {
	ListUsers(context.Context, *models.ULIDCursor) (*models.UserPage, error)
	CreateUser(context.Context, *models.User) error
	UpdateUser(context.Context, *models.User) error
	RetrieveUser(context.Context, ulid.ULID) (*models.User, error)
	DeleteUser(context.Context, ulid.ULID) error
	ListUsersExcludingExperimentReviewers(ctx context.Context, experimentID ulid.ULID, page *models.ULIDCursor) (*models.UserPage, error)
}

// IntegrationStore is an interface for storing and retrieving integrations.
type IntegrationStore interface {
	ListIntegrations(ctx context.Context, page *models.ULIDCursor) (*models.IntegrationsPage, error)
	CreateIntegration(context.Context, *models.Integration) error
	RetrieveIntegration(context.Context, ulid.ULID) (*models.Integration, error)
	UpdateIntegration(context.Context, *models.Integration) error
	UpdateIntegrationStatus(ctx context.Context, id ulid.ULID, status client.Status) error
	AtomicUpdateIntegrationStatus(ctx context.Context, id ulid.ULID, expect, next client.Status) error
	DeleteIntegration(context.Context, ulid.ULID) error
}

// MCPPromptStore is an interface for storing and retrieving MCP prompts.
type MCPPromptStore interface {
	ListMCPPrompts(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPPromptPage, error)
	CreateMCPPrompt(context.Context, *models.MCPPrompt) error
	RetrieveMCPPrompt(context.Context, ulid.ULID) (*models.MCPPrompt, error)
	UpdateMCPPrompt(context.Context, *models.MCPPrompt) error
	DeleteMCPPrompt(context.Context, ulid.ULID) error
}

// MCPResourceStore is an interface for storing and retrieving MCP resources.
type MCPResourceStore interface {
	ListMCPResources(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPResourcePage, error)
	CreateMCPResource(context.Context, *models.MCPResource) error
	RetrieveMCPResource(context.Context, ulid.ULID) (*models.MCPResource, error)
	UpdateMCPResource(context.Context, *models.MCPResource) error
	DeleteMCPResource(context.Context, ulid.ULID) error
}

// MCPToolStore is an interface for storing and retrieving MCP tools.
type MCPToolStore interface {
	ListMCPTools(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPToolPage, error)
	CreateMCPTool(context.Context, *models.MCPTool) error
	RetrieveMCPTool(context.Context, ulid.ULID) (*models.MCPTool, error)
	UpdateMCPTool(context.Context, *models.MCPTool) error
	DeleteMCPTool(context.Context, ulid.ULID) error
}

// DashboardSummaryStore is an interface for retrieving dashboard summary data.
type DashboardSummaryStore interface {
	RetrieveMainDashboardSummary(ctx context.Context, numNewestAgents int) (*models.MainDashboardSummary, error)
}

// SetupBannerStore is an interface for retrieving counts to determine if a setup banner should be displayed on a page.
type SetupBannerStore interface {
	RetrieveDashboardSetupBannerCounts(ctx context.Context) (*models.SetupDashboardBannerCounts, error)
}

// MediaStore is an interface for storing and retrieving user-uploaded media files.
type MediaStore interface {
	ListMedia(context.Context, *models.MediaCursor) (*models.MediaPage, error)
	CreateMedia(context.Context, *models.Media) error
	RetrieveMedia(context.Context, ulid.ULID) (*models.Media, error)
	UpdateMedia(context.Context, *models.Media) error
	DeleteMedia(context.Context, ulid.ULID) error
}

// NotificationStore is an interface for storing and retrieving notifications.
type NotificationStore interface {
	ListNotifications(context.Context, ulid.ULID, *models.ULIDCursor) (*models.NotificationPage, error)
	CreateNotification(context.Context, *models.Notification) error
	RetrieveNotification(context.Context, ulid.ULID) (*models.Notification, error)
	UpdateNotification(context.Context, *models.Notification) error
	DeleteNotification(context.Context, ulid.ULID) error
}

// GrantStore persists and redeems Vero-backed grant rows ([models.Grant], [models.Redemption]).
type GrantStore interface {
	CreateGrant(context.Context, *models.Grant) error
	RedeemGrant(context.Context, string) (*models.Redemption, error)
}

// CofferStore persists coffer secrets and key metadata.
type CofferStore interface {
	// --- CofferSecret ---

	CreateSecret(ctx context.Context, row *models.CofferSecret) error
	ReplaceSecret(ctx context.Context, namespace string, id ulid.ULID, ciphertext, keyID []byte) error
	RetrieveSecret(ctx context.Context, namespace string, id ulid.ULID) (*models.CofferSecret, error)
	DeleteSecret(ctx context.Context, namespace string, id ulid.ULID) error
	CompareAndSwapSecret(ctx context.Context, namespace string, id ulid.ULID, oldCipher, newCipher, newKeyID []byte) error
	ListSecrets(ctx context.Context, cursor *models.CofferSecretCursor) (*models.CofferSecretPage, error)
	CountSecrets(ctx context.Context, cursor *models.CofferSecretCursor) (int64, error)

	// --- CofferKey ---

	CreateCofferKey(ctx context.Context, row *models.CofferKey) error
	ListCofferKeys(ctx context.Context) ([]*models.CofferKey, error)
	RetrieveCofferKey(ctx context.Context, keyID []byte) (*models.CofferKey, error)
}
