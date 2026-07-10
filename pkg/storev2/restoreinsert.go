package store

// This file contains the functions for inserting rows into the database for
// restore operations that do not require the Create* side effects. These are
// not added to the [CompleteStore] interface or anywhere else because they are
// only used for restore operations.

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/crud"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
)

// InsertUser inserts a user row for restore without CreateUser side effects.
func (tx *Txn) InsertUser(row *models.User) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Users.Queries.Create, row)
}

// InsertProvider inserts a provider row for restore without CreateProvider side effects.
func (tx *Txn) InsertProvider(row *models.Provider) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Providers.Queries.Create, row)
}

// InsertLicense inserts a model license row for restore.
func (tx *Txn) InsertLicense(row *models.License) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Licenses.Queries.Create, row)
}

// InsertModel inserts a model row for restore.
func (tx *Txn) InsertModel(row *models.Model) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Models.Queries.Create, row)
}

// InsertUsage inserts a usage row for restore.
func (tx *Txn) InsertUsage(row *models.Usage) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Usage.Queries.Create, row)
}

// InsertAgent inserts an agent row for restore without CreateAgent slug rewrites.
func (tx *Txn) InsertAgent(row *models.Agent) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Agents.Queries.Create, row)
}

// InsertBAO inserts a business aligned objective row for restore.
func (tx *Txn) InsertBAO(row *models.BAO) (sql.Result, error) {
	return insertRestoreModel(tx, crud.BAOs.Queries.Create, row)
}

// InsertTask inserts a task row for restore without CreateTask side effects.
func (tx *Txn) InsertTask(row *models.Task) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Tasks.Queries.Create, row)
}

// InsertMetric inserts a metric row for restore without task state recalculation.
func (tx *Txn) InsertMetric(row *models.Metric) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Metrics.Queries.Create, row)
}

// InsertReview inserts a review row for restore.
func (tx *Txn) InsertReview(row *models.Review) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Reviews.Queries.Create, row)
}

// InsertIntegration inserts an integration row for restore.
func (tx *Txn) InsertIntegration(row *models.Integration) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Integrations.Queries.Create, row)
}

// InsertMCPPrompt inserts an MCP prompt row for restore.
func (tx *Txn) InsertMCPPrompt(row *models.MCPPrompt) (sql.Result, error) {
	return insertRestoreModel(tx, crud.MCPPrompts.Queries.Create, row)
}

// InsertMCPResource inserts an MCP resource row for restore.
func (tx *Txn) InsertMCPResource(row *models.MCPResource) (sql.Result, error) {
	return insertRestoreModel(tx, crud.MCPResources.Queries.Create, row)
}

// InsertMCPTool inserts an MCP tool row for restore.
func (tx *Txn) InsertMCPTool(row *models.MCPTool) (sql.Result, error) {
	return insertRestoreModel(tx, crud.MCPTools.Queries.Create, row)
}

// InsertSchema inserts a schema row for restore.
func (tx *Txn) InsertSchema(row *models.Schema) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Schemas.Queries.Create, row)
}

// InsertProviderCredential inserts a provider_credentials row for restore.
func (tx *Txn) InsertProviderCredential(row *models.ProviderCredential) (sql.Result, error) {
	return insertRestoreModel(tx, crud.ProviderCredentials.Queries.Create, row)
}

// InsertComment inserts a comment row for restore.
func (tx *Txn) InsertComment(row *models.Comment) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Comments.Queries.Create, row)
}

// InsertMedia inserts a media row for restore without recomputing metadata.
func (tx *Txn) InsertMedia(row *models.Media) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Media.Queries.Create, row)
}

// InsertNotification inserts a notification row for restore.
func (tx *Txn) InsertNotification(row *models.Notification) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Notifications.Queries.Create, row)
}

// InsertCofferSecret inserts a coffer secret row for restore.
func (tx *Txn) InsertCofferSecret(row *models.CofferSecret) (sql.Result, error) {
	return insertRestoreModel(tx, crud.CofferSecrets.Queries.Create, row)
}

// InsertCofferKey inserts a coffer key row for restore.
func (tx *Txn) InsertCofferKey(row *models.CofferKey) (sql.Result, error) {
	return insertRestoreModel(tx, crud.CofferKeys.Queries.Create, row)
}

// InsertExperiment inserts an experiment row for restore.
func (tx *Txn) InsertExperiment(row *models.Experiment) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Experiments.Queries.Create, row)
}

// InsertGeneration inserts a generation row for restore.
func (tx *Txn) InsertGeneration(row *models.Generation) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Generations.Queries.Create, row)
}

// InsertGenerationMedia inserts a generation_media composite row for restore.
func (tx *Txn) InsertGenerationMedia(row *models.GenerationMedia) (sql.Result, error) {
	return insertRestoreModel(tx, crud.GenerationMedia.Queries.Create, row)
}

// InsertTestCase inserts a test case row for restore.
func (tx *Txn) InsertTestCase(row *models.TestCase) (sql.Result, error) {
	return insertRestoreModel(tx, crud.TestCases.Queries.Create, row)
}

// InsertTestCaseVersion inserts a test_case_versions row for restore.
func (tx *Txn) InsertTestCaseVersion(row *models.TestCaseVersion) (sql.Result, error) {
	return insertRestoreModel(tx, crud.TestCaseVersions.Queries.Create, row)
}

// InsertTaskTestCase inserts a task_test_cases composite row for restore.
func (tx *Txn) InsertTaskTestCase(row *models.TaskTestCase) (sql.Result, error) {
	return insertRestoreModel(tx, crud.TaskTestCases.Queries.Create, row)
}

// InsertExperimentPrompt inserts an experiment_prompts composite row for restore.
func (tx *Txn) InsertExperimentPrompt(row *models.ExperimentPrompt) (sql.Result, error) {
	return insertRestoreModel(tx, crud.ExperimentPrompts.Queries.Create, row)
}

// InsertExperimentResource inserts an experiment_resources composite row for restore.
func (tx *Txn) InsertExperimentResource(row *models.ExperimentResource) (sql.Result, error) {
	return insertRestoreModel(tx, crud.ExperimentResources.Queries.Create, row)
}

// InsertExperimentTool inserts an experiment_tools composite row for restore.
func (tx *Txn) InsertExperimentTool(row *models.ExperimentTool) (sql.Result, error) {
	return insertRestoreModel(tx, crud.ExperimentTools.Queries.Create, row)
}

// InsertExperimentTestCase inserts an experiment_test_cases composite row for restore.
func (tx *Txn) InsertExperimentTestCase(row *models.ExperimentTestCase) (sql.Result, error) {
	return insertRestoreModel(tx, crud.ExperimentTestCases.Queries.Create, row)
}

// InsertScore inserts a score composite row for restore.
func (tx *Txn) InsertScore(row *models.Score) (sql.Result, error) {
	return insertRestoreModel(tx, crud.Scores.Queries.Create, row)
}

// insertRestoreModel executes a raw CREATE query using model create params.
func insertRestoreModel[M tidal.Model](tx *Txn, query string, row M) (sql.Result, error) {
	return tx.Exec(query, row.Params(tidal.Create)...)
}
