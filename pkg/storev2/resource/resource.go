package resource

import "go.rtnl.ai/ulid"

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
	License
	Media
	Metric
	Model
	Notification
	Object
	Provider
	Review
	Schema
	Task
	TaskVersion
	TestCase
	User

	// TODO: remove after v1 api has been replaced.
	Run
	Feedback
	MCPPrompt
	MCPResource
	MCPTool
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
	"license",
	"media",
	"metric",
	"model",
	"notification",
	"object",
	"provider",
	"review",
	"schema",
	"task",
	"task_version",
	"test_case",
	"user",

	// TODO: remove after v1 api has been replaced.
	"run",
	"feedback",
	"mcp_prompt",
	"mcp_resource",
	"mcp_tool",
}

// Reference associates a resource with a foreign key ID.
type Reference struct {
	Resource Resource
	ID       ulid.ULID
}

func (r Reference) TableName() string {
	return r.Resource.String() + "s"
}
