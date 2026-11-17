package tools

import (
	"slices"

	"go.rtnl.ai/endeavor/pkg/errors"
)

// Stores a canonical string identifier for an Endeavor MCP tool.
type Name string

// NOTE: ensure every name is registered in [registeredNames] below.
const (
	// General tools
	StatusToolName Name = "status"

	// Agent tools
	CreateAgentToolName Name = "create_agent"
	GetAgentToolName    Name = "get_agent"
	ListAgentsToolName  Name = "list_agents"
	UpdateAgentToolName Name = "update_agent"

	// Model tools
	ListModelsToolName Name = "list_models"

	// Experiment tools
	CreateExperimentToolName          Name = "create_experiment"
	GetExperimentToolName             Name = "get_experiment"
	UpdateExperimentTestCasesToolName Name = "update_experiment_test_cases"
	RunExperimentToolName             Name = "run_experiment"
	CloneExperimentToolName           Name = "clone_experiment"
	ListExperimentsToolName           Name = "list_experiments"
	CompareExperimentsToolName        Name = "compare_experiments"

	// Generation tools
	GetGenerationToolName   Name = "get_generation"
	ListGenerationsToolName Name = "list_generations"

	// Task tools
	GetTaskToolName    Name = "get_task"
	ListTasksToolName  Name = "list_tasks"
	CreateTaskToolName Name = "create_task"
	UpdateTaskToolName Name = "update_task"

	// Test case tools
	GetTestCaseToolName    Name = "get_test_case"
	ListTestCasesToolName  Name = "list_test_cases"
	CreateTestCaseToolName Name = "create_test_case"

	// Media tools
	ListMediaToolName Name = "list_media"

	// Release tools
	ListReleasesToolName  Name = "list_releases"
	GetReleaseToolName    Name = "get_release"
	CreateReleaseToolName Name = "create_release"
	DeployReleaseToolName Name = "deploy_release"
	RetireReleaseToolName Name = "retire_release"
	CallReleaseToolName   Name = "call_release"

	// Tool call (/mcp/api) tools
	ToolCallToolName Name = "tool_call"
	ToolHelpToolName Name = "tool_help"
)

// A list of all of the registered canonical tool names.
var registeredNames = map[Name]struct{}{
	// General tools
	StatusToolName: {},

	// Agent tools
	CreateAgentToolName: {},
	GetAgentToolName:    {},
	ListAgentsToolName:  {},
	UpdateAgentToolName: {},

	// Model tools
	ListModelsToolName: {},

	// Experiment tools
	CreateExperimentToolName:          {},
	GetExperimentToolName:             {},
	UpdateExperimentTestCasesToolName: {},
	RunExperimentToolName:             {},
	CloneExperimentToolName:           {},
	ListExperimentsToolName:           {},
	CompareExperimentsToolName:        {},

	// Generation tools
	GetGenerationToolName:   {},
	ListGenerationsToolName: {},

	// Task tools
	GetTaskToolName:    {},
	ListTasksToolName:  {},
	CreateTaskToolName: {},
	UpdateTaskToolName: {},

	// Test case tools
	GetTestCaseToolName:    {},
	ListTestCasesToolName:  {},
	CreateTestCaseToolName: {},

	// Media tools
	ListMediaToolName: {},

	// Release tools
	ListReleasesToolName:  {},
	GetReleaseToolName:    {},
	CreateReleaseToolName: {},
	DeployReleaseToolName: {},
	RetireReleaseToolName: {},
	CallReleaseToolName:   {},
}

// Validates one canonical tool name against the registered names.
func ParseName(value string) (Name, error) {
	name := Name(value)
	if _, ok := registeredNames[name]; !ok && name != ToolCallToolName && name != ToolHelpToolName {
		return "", errors.Fmt("unknown MCP tool name %q", value)
	}
	return name, nil
}

// Validates a list of canonical tool names and rejects duplicates.
func ParseNames(values []string) ([]Name, error) {
	names := make([]Name, 0, len(values))
	seen := make(map[Name]struct{}, len(values))
	for _, value := range values {
		name, err := ParseName(value)
		if err != nil {
			return nil, err
		}
		if _, ok := seen[name]; ok {
			return nil, errors.Fmt("duplicate tool name %q", name)
		}
		seen[name] = struct{}{}
		names = append(names, name)
	}
	return names, nil
}

// Returns the registered canonical tool names in stable order.
func Names() []Name {
	names := make([]Name, 0, len(registeredNames))
	for name := range registeredNames {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}
