package namespace

const (
	LLMs            = "llms"
	Experiments     = "experiments"
	Tasks           = "tasks"
	TestCases       = "test_cases"
	PromptTemplates = "prompt_templates"
	Metrics         = "metrics"
	Runs            = "runs"
	Generations     = "generations"
	Documents       = "documents"
	Agents          = "agents"
	Workflows       = "workflows"
)

var AllNamespaces = map[string]struct{}{
	LLMs:            {},
	Experiments:     {},
	Tasks:           {},
	TestCases:       {},
	PromptTemplates: {},
	Metrics:         {},
	Runs:            {},
	Generations:     {},
	Documents:       {},
	Agents:          {},
	Workflows:       {},
}
