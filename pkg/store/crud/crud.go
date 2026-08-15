// Package crud provides shared CRUD and composite store helpers for storev2
// models. Each table has a corresponding [tidal.CRUD] instance for basic CRUD
// operations, and a corresponding [Composite] instance for composite-key
// operations.
//
// Example usage of [NewComposite]:
//
//	var taskTestCases = NewComposite[*models.TaskTestCase]("task_test_cases", "task_id", "test_case_id")
//	row, err := taskTestCases.Retrieve(tx,
//	    sql.Named("task_id", taskID),
//	    sql.Named("test_case_id", testCaseID),
//	)
package crud

import (
	"fmt"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/model"
	"go.rtnl.ai/tidal/store"
)

func init() {
	// Adapt CRUD queries as necessary to support JOINS and other complex relations.
	adaptQueries()
}

var (
	Agents                  = tidal.New[*models.Agent]("agents")
	BAOs                    = tidal.New[*models.BAO]("business_aligned_objectives")
	Categories              = tidal.New[*models.Category]("categories")
	Comments                = tidal.New[*models.Comment]("comments")
	Environments            = tidal.New[*models.Environment]("environments")
	Experiments             = tidal.New[*models.Experiment]("experiments")
	Generations             = tidal.New[*models.Generation]("generations")
	Grants                  = tidal.New[*models.Grant]("grants")
	Integrations            = tidal.New[*models.Integration]("integrations")
	IntegrationClients      = tidal.New[*models.IntegrationClient]("integration_clients")
	Licenses                = tidal.New[*models.License]("model_licenses")
	MCPPrompts              = tidal.New[*models.MCPPrompt]("mcp_prompts")
	MCPResources            = tidal.New[*models.MCPResource]("mcp_resources")
	MCPTools                = tidal.New[*models.MCPTool]("mcp_tools")
	Media                   = tidal.New[*models.Media]("media")
	Metrics                 = tidal.New[*models.Metric]("metrics")
	ModelGovernancePolicies = tidal.New[*models.ModelGovernancePolicy]("model_governance_policies")
	Models                  = store.New[*models.Model]("models")
	Notifications           = tidal.New[*models.Notification]("notifications")
	OIDCClients             = tidal.New[*models.OIDCClient]("oidc_clients")
	OAuthFlows              = tidal.New[*models.OAuthFlow]("oauth_flows")
	Providers               = tidal.New[*models.Provider]("providers")
	Releases                = tidal.New[*models.Release]("releases")
	Reviews                 = tidal.New[*models.Review]("reviews")
	Schemas                 = tidal.New[*models.Schema]("schemas")
	Tasks                   = tidal.New[*models.Task]("tasks")
	TestCases               = tidal.New[*models.TestCase]("test_cases")
	TestCaseVersions        = tidal.New[*models.TestCaseVersion]("test_case_versions")
	Usage                   = tidal.New[*models.Usage]("usage")
	Users                   = tidal.New[*models.User]("users")

	CofferKeys            = NewComposite[*models.CofferKey]("coffer_keys", "key_id")
	CofferSecrets         = NewComposite[*models.CofferSecret]("coffer_secrets", "namespace", "id")
	ExperimentPrompts     = NewComposite[*models.ExperimentPrompt]("experiment_prompts", "experiment_id", "prompt_id")
	ExperimentResources   = NewComposite[*models.ExperimentResource]("experiment_resources", "experiment_id", "resource_id")
	ExperimentTestCases   = NewComposite[*models.ExperimentTestCase]("experiment_test_cases", "experiment_id", "test_case_version_id")
	ExperimentTools       = NewComposite[*models.ExperimentTool]("experiment_tools", "experiment_id", "tool_id")
	GenerationMedia       = NewComposite[*models.GenerationMedia]("generation_media", "generation_id", "media_id")
	IntegrationCategories = NewComposite[*models.IntegrationCategory]("integration_categories", "integration_id", "category_id")
	ProviderCredentials   = NewComposite[*models.ProviderCredential]("provider_credentials", "provider_id", "secret_id")
	ReleaseIntegrations   = NewComposite[*models.ReleaseIntegration]("release_integrations", "release_id", "integration_id")
	Scores                = NewComposite[*models.Score]("scores", "reviewer_id", "generation_id", "metric_id")
	TaskTestCases         = NewComposite[*models.TaskTestCase]("task_test_cases", "task_id", "test_case_id")
	TestCaseAttachments   = NewComposite[*models.TestCaseAttachment]("test_case_attachments", "test_case_version_id", "media_id")
)

// Called at init to modify the CRUD queries as necessary.
func adaptQueries() {
	// Join provider_name when listing or retrieving models.
	Models.Queries.List = fmt.Sprintf(`SELECT %s, p.name as provider_name
	FROM models m LEFT JOIN providers p ON m.provider_id = p.id`,
		store.FieldList("m", Models.Fields(model.List)))

	Models.Queries.Retrieve = fmt.Sprintf(`SELECT %s, p.name as provider_name
	FROM models m LEFT JOIN providers p ON m.provider_id = p.id WHERE m.`,
		store.FieldList("m", Models.Fields(model.Retrieve)))
}
