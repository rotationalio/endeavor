package resource

import "strings"

//go:generate enumify -names resourceNames

// Resource is used by both GenericForeign keys to identify the table to collect the
// related object from and by the attrs package to identify resource that is being
// labeled in trace attributes.
//
// Resources are basically a list of names of our models, which is why they are in the
// store package. They are separate from the models package to avoid name conflicts with
// the model names and so that we only have to write resource.Agent instead of something
// like enum.ResourceAgent or store.ResourceAgent.
//
// Models may have a Resource() method that returns the resource type for the model.
type Resource uint8

const (
	Unknown Resource = iota
	Agent
	BAO
	CofferSecret
	Comment
	Environment
	Experiment
	Generation
	ModelGovernancePolicy
	Grant
	Integration
	IntegrationPrompt
	IntegrationResource
	IntegrationTool
	License
	Media
	Metric
	Model
	ModelUsage
	Notification
	Object
	OperationMetrics
	PerformanceMetrics
	Provider
	ProviderCredential
	Review
	Schema
	Task
	TaskVersion
	DeployedTask
	TestCase
	TestCaseVersion
	TestCaseAttachment
	UsageMetrics
	User
)

var resourceNames = []string{
	"unknown",
	"agent",
	"bao",
	"coffer_secret",
	"comment",
	"environment",
	"experiment",
	"generation",
	"mgp",
	"grant",
	"integration",
	"integration_prompt",
	"integration_resource",
	"integration_tool",
	"license",
	"media",
	"metric",
	"model",
	"model_usage",
	"notification",
	"object",
	"operation_metrics",
	"performance_metrics",
	"provider",
	"provider_credential",
	"review",
	"schema",
	"task",
	"task_version",
	"deployed_task",
	"test_case",
	"test_case_version",
	"test_case_attachment",
	"usage_metrics",
	"user",
}

func (r Resource) DisplayName() string {
	return strings.ReplaceAll(resourceNames[r], "_", " ")
}
