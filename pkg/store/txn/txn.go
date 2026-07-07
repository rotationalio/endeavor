package txn

import (
	"context"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Txn is a storage interface for executing multiple operations against the database so
// that if all operations succeed, the transaction can be committed. If any operation
// fails, the transaction can be rolled back to ensure that the database is not left in
// an inconsistent state. Txn should have similar methods to the Store interface, but
// without requiring the context (this is passed to the transaction when it is created).
type Txn interface {
	Commit() error
	Rollback() error

	// Iterate streams every row from table (registry name) using the registry entry's ORDER BY for backup.
	Iterate(ctx context.Context, table string, v RowVisitor) error
	// Load inserts or upserts a single row as part of restore; the model must match the table's registry entry.
	Load(ctx context.Context, table string, mode RestoreMode, m models.Model) error

	AgentTxn
	CommentTxn
	DashboardSummaryTxn
	ExperimentTxn
	FeedbackTxn
	GenerationTxn
	GrantTxn
	IntegrationTxn
	LLMTxn
	MCPPromptTxn
	MCPResourceTxn
	MCPToolTxn
	MediaTxn
	MetricTxn
	NotificationTxn
	ReviewTxn
	RunTxn
	SetupBannerTxn
	TaskTxn
	TestCaseTxn
	UserTxn
	CofferTxn
}

// LLMTxn handles storing and retrieving metadata about available LLMs that can be
// used to execute generations. LLMS can be identified either with their ULID or a
// slug representation of their name.
type LLMTxn interface {
	ListLLMs(*models.ULIDCursor) (*models.LLMPage, error)
	CreateLLM(*models.LLM) error
	RetrieveLLM(any) (*models.LLM, error)
	UpdateLLM(*models.LLM) error
	DeleteLLM(ulid.ULID) error
}

// AgentTxn handles storing and retrieving agents from the database backend. Agents
// can be identified either with their ULID or a slug representation of their name.
type AgentTxn interface {
	ListAgents(*models.ULIDCursor) (*models.AgentPage, error)
	CreateAgent(*models.Agent) error
	AgentExists(any) (ulid.ULID, error)
	SlugifyAgent(string) (string, error)
	RetrieveAgent(any) (*models.Agent, error)
	UpdateAgent(*models.Agent) error
	DeleteAgent(ulid.ULID) error
}

// TaskTxn handles storing and retrieving tasks. Tasks are always associated with an
// agent; and are generally interacted with at a high level from an Agent context.
type TaskTxn interface {
	ListTasks(agentID ulid.ULID, page *models.ULIDCursor) (*models.TaskPage, error)
	CreateTask(*models.Task) error
	TaskExists(any) (ulid.ULID, error)
	SlugifyTask(title string, agentID ulid.ULID) (string, error)
	RetrieveTask(any) (*models.Task, error)
	UpdateTask(*models.Task) error
	DeleteTask(ulid.ULID) error
}

// MetricTxn handles storing and retrieving metric definitions. Metrics are always
// associated with a task and are generally interacted with at a high level from the
// Task context.
type MetricTxn interface {
	ListMetrics(taskID ulid.ULID, page *models.ULIDCursor) (*models.MetricPage, error)
	CreateMetric(*models.Metric) error
	RetrieveMetric(ulid.ULID) (*models.Metric, error)
	UpdateMetric(*models.Metric) error
	DeleteMetric(ulid.ULID) error
}

// TestCaseTxn is an interface for storing and retrieving test cases. TestCases are a
// special form of LLM input that is used in experiments to validate the behavior of an
// LLM, prompt, and set of parameters. TestCases are always associated with a task and
// are usually interacted with at a high level from the Task context (though in some
// cases they may be managed independently).
type TestCaseTxn interface {
	ListTestCases(taskID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error)
	CreateTestCase(*models.TestCase) error
	RetrieveTestCase(ulid.ULID) (*models.TestCase, error)
	UpdateTestCase(*models.TestCase) error
	DeleteTestCase(ulid.ULID) error
}

// ExperimentTxn handles storing and retrieving experiments. Experiments are always
// associated with tasks and are generally interacted at a high level from the Task
// context.
type ExperimentTxn interface {
	ListExperiments(taskID ulid.ULID, page *models.ULIDCursor) (*models.ExperimentPage, error)
	CreateExperiment(*models.Experiment) error
	SlugifyExperiment(title string, taskID ulid.ULID) (string, error)
	RetrieveExperiment(any) (*models.Experiment, error)
	UpdateExperiment(*models.Experiment) error
	DeleteExperiment(ulid.ULID) error
}

// RunTxn handles storing and retrieving runs. Runs are always associated with an
// experiment and are generally interacted at a high level from the Experiment context.
type RunTxn interface {
	RunTaskTxn
	ListRuns(experimentID ulid.ULID, page *models.ULIDCursor) (*models.RunPage, error)
	CreateRun(*models.Run) error
	RetrieveRun(ulid.ULID) (*models.Run, error)
	UpdateRun(*models.Run) error
	DeleteRun(ulid.ULID) error
}

// RunTaskTxn handles storing and retrieving the association of runs to test cases
// and generations as well as the status aggregation of all underlying tasks in the run.
type RunTaskTxn interface {
	ListRunTasks(runID ulid.ULID) ([]*models.RunTask, error)
	CreateRunTask(*models.RunTask) error
	RetrieveRunTask(runID, testCaseID ulid.ULID) (*models.RunTask, error)
	LookupRunTask(generationID ulid.ULID) (*models.RunTask, error)
	UpdateRunTask(*models.RunTask) error
	DeleteRunTask(runID, testCaseID ulid.ULID) error
}

// GenerationTxn handles storing and retrieving generations created by an LLM,
// including text and images and collects any associated metadata with the generation.
// A generation can be associated with a Run or can be created independently by the user
// as part of a requested task. Because generations are generic, they are treated as a
// standalone resource and are not scoped to a parent resource like Runs or Experiments.
//
// TODO: right now generations are associated with an experiment in the list context;
// we should instead return an iterable that can filter by experiment, task, or run.
type GenerationTxn interface {
	ListGenerations(experimentID ulid.ULID, page *models.ULIDCursor) (*models.GenerationPage, error)
	CreateGeneration(*models.Generation) error
	RetrieveGeneration(ulid.ULID) (*models.Generation, error)
	UpdateGeneration(*models.Generation) error
	DeleteGeneration(ulid.ULID) error
}

// CommentStore is an interface for storing and retrieving comments on any object that
// can be commented on. Comments are used for reviews and feedback and can be associated
// with any model (notably generations and experiments).
type CommentTxn interface {
	ListComments(objectID ulid.ULID, objectType enum.ContentType, page *models.ULIDCursor) (*models.CommentPage, error)
	CreateComment(comment *models.Comment) error
	RetrieveComment(commentID ulid.ULID) (*models.Comment, error)
	UpdateComment(comment *models.Comment) error
	DeleteComment(commentID ulid.ULID) error
	DeleteAllComments(objectID ulid.ULID, objectType enum.ContentType) error
}

// ReviewTxn handles storing and retrieving reviews on experiments, which define a
// request for a user to perform a review of a set of generations associated with the
// experiment. Reviews are always associated with an experiment and a user and are
// primarily used to keep track of the status of a user's progress on a review.
type ReviewTxn interface {
	ListReviews(page *models.ReviewCursor) (*models.ReviewPage, error)
	CreateReview(*models.Review) error
	RetrieveReview(ulid.ULID) (*models.Review, error)
	LookupReview(experimentID ulid.ULID, userID ulid.ULID) (*models.Review, error)
	UpdateReview(*models.Review) error
	UpdateReviewCounts(ulid.ULID) error
	DeleteReview(ulid.ULID) error
}

// FeedbackTxn is an interface for storing and retrieving feedback. Feedback maps a
// user's responses about the quality of generations to specific metrics defined on the
// experiment. Feedback is always associated with an experiment and is the primary
// aggregation container for all metrics related to the experiment.
type FeedbackTxn interface {
	ListFeedback(experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error)
	ListEvaluations(experimentID ulid.ULID, page *models.ULIDCursor) (*models.FeedbackPage, error)
	ListEvaluationsSummary(experimentID ulid.ULID) ([]*models.EvaluationsSummary, error)
	CreateFeedback(*models.Feedback) error
	RetrieveFeedback(ulid.ULID) (*models.Feedback, error)
	GenerationFeedback(generationID, userID ulid.ULID) (*models.Feedback, error)
	UpdateFeedback(*models.Feedback) error
	DeleteFeedback(ulid.ULID) error
}

// UserTxn is an interface for storing and retrieving users. Users are cached records
// from Quarterdeck used to associate feedback and reviews with specific user info.
type UserTxn interface {
	ListUsers(*models.ULIDCursor) (*models.UserPage, error)
	CreateUser(*models.User) error
	UpdateUser(*models.User) error
	RetrieveUser(ulid.ULID) (*models.User, error)
	DeleteUser(ulid.ULID) error
	ListUsersExcludingExperimentReviewers(experimentID ulid.ULID, page *models.ULIDCursor) (*models.UserPage, error)
}

// IntegrationTxn is an interface for storing and retrieving integrations.
type IntegrationTxn interface {
	ListIntegrations(*models.ULIDCursor) (*models.IntegrationsPage, error)
	CreateIntegration(*models.Integration) error
	RetrieveIntegration(ulid.ULID) (*models.Integration, error)
	UpdateIntegration(*models.Integration) error
	UpdateIntegrationStatus(id ulid.ULID, status client.Status) error
	AtomicUpdateIntegrationStatus(id ulid.ULID, expect, next client.Status) error
	DeleteIntegration(ulid.ULID) error
}

// MCPPromptTxn is an interface for storing and retrieving MCP prompts.
type MCPPromptTxn interface {
	ListMCPPrompts(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPPromptPage, error)
	CreateMCPPrompt(*models.MCPPrompt) error
	RetrieveMCPPrompt(ulid.ULID) (*models.MCPPrompt, error)
	UpdateMCPPrompt(*models.MCPPrompt) error
	DeleteMCPPrompt(ulid.ULID) error
}

// MCPResourceTxn is an interface for storing and retrieving MCP resources.
type MCPResourceTxn interface {
	ListMCPResources(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPResourcePage, error)
	CreateMCPResource(*models.MCPResource) error
	RetrieveMCPResource(ulid.ULID) (*models.MCPResource, error)
	UpdateMCPResource(*models.MCPResource) error
	DeleteMCPResource(ulid.ULID) error
}

// MCPToolTxn is an interface for storing and retrieving MCP tools.
type MCPToolTxn interface {
	ListMCPTools(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPToolPage, error)
	CreateMCPTool(*models.MCPTool) error
	RetrieveMCPTool(ulid.ULID) (*models.MCPTool, error)
	UpdateMCPTool(*models.MCPTool) error
	DeleteMCPTool(ulid.ULID) error
}

// DashboardSummaryTxn is an interface for retrieving dashboard summary data.
type DashboardSummaryTxn interface {
	RetrieveMainDashboardSummary(numNewestAgents int) (*models.MainDashboardSummary, error)
}

// SetupBannerTxn is an interface for retrieving counts to determine if a setup banner should be displayed on a page.
type SetupBannerTxn interface {
	RetrieveDashboardSetupBannerCounts() (*models.SetupDashboardBannerCounts, error)
}

// MediaTxn is an interface for storing and retrieving user-uploaded media files.
type MediaTxn interface {
	ListMedia(*models.MediaCursor) (*models.MediaPage, error)
	CreateMedia(*models.Media) error
	RetrieveMedia(ulid.ULID) (*models.Media, error)
	UpdateMedia(*models.Media) error
	DeleteMedia(ulid.ULID) error
}

// NotificationTxn is an interface for storing and retrieving notifications.
type NotificationTxn interface {
	ListNotifications(recipientID ulid.ULID, page *models.ULIDCursor) (*models.NotificationPage, error)
	CreateNotification(*models.Notification) error
	RetrieveNotification(ulid.ULID) (*models.Notification, error)
	UpdateNotification(*models.Notification) error
	DeleteNotification(ulid.ULID) error
}

// GrantTxn persists and redeems Vero-backed grant rows ([models.Grant], [models.Redemption]).
type GrantTxn interface {
	CreateGrant(*models.Grant) error
	RedeemGrant(string) (*models.Redemption, error)
}

// CofferTxn persists coffer secrets and key metadata.
type CofferTxn interface {
	// --- CofferSecret ---

	CreateSecret(row *models.CofferSecret) error
	ReplaceSecret(namespace string, id ulid.ULID, ciphertext, keyID []byte) error
	RetrieveSecret(namespace string, id ulid.ULID) (*models.CofferSecret, error)
	DeleteSecret(namespace string, id ulid.ULID) error
	CompareAndSwapSecret(namespace string, id ulid.ULID, oldCipher, newCipher, newKeyID []byte) error
	ListSecrets(cursor *models.CofferSecretCursor) (*models.CofferSecretPage, error)
	CountSecrets(cursor *models.CofferSecretCursor) (int64, error)

	// --- CofferKey ---

	CreateCofferKey(row *models.CofferKey) error
	ListCofferKeys() ([]*models.CofferKey, error)
	RetrieveCofferKey(keyID []byte) (*models.CofferKey, error)

	// --- Coffer CLI Retire Key ---

	MarkCofferKeyRetired(keyID []byte, retiredAt time.Time) error
	LockCofferTables() error
}
