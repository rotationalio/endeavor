package namespace

const (
	// Models
	LLMs        = "llms"
	Experiments = "experiments"
	Tasks       = "tasks"
	TestCases   = "test_cases"
	Metrics     = "metrics"
	Runs        = "runs"
	Generations = "generations"
	Documents   = "documents"
	Agents      = "agents"
	Workflows   = "workflows"
	Reviews     = "reviews"
	Feedback    = "feedback"

	// Indexes
	AgentsIndex      = "agents_index"
	TasksIndex       = "tasks_index"
	ExperimentsIndex = "experiments_index"
)

var AllNamespaces = map[string]struct{}{
	LLMs:             {},
	Experiments:      {},
	Tasks:            {},
	TestCases:        {},
	Metrics:          {},
	Runs:             {},
	Generations:      {},
	Documents:        {},
	Agents:           {},
	Workflows:        {},
	Reviews:          {},
	Feedback:         {},
	AgentsIndex:      {},
	TasksIndex:       {},
	ExperimentsIndex: {},
}
