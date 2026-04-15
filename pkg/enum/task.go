package enum

//go:generate enumify

// TaskState represents the current state of a task (e.g. draft, experimenting, deployed).
// It is used in place of TaskStatus (located in enum/status.go) which is currently used to set
// the status of other resources such as generations and runs.
type TaskState uint8

type TaskAction uint8

// =============================================================================
// TaskState
// =============================================================================
const (
	TaskStateUnknown TaskState = iota
	TaskStateDraft
	TaskStateExperimenting
	TaskStateDeployed
)

var taskStateNames = [][]string{
	// Names (parse / string representation)
	{
		"unknown",
		"draft",
		"experimenting",
		"deployed",
	},
	// Badge CSS classes (full class strings for BadgeColor)
	{
		"badge badge-subtle-secondary",
		"badge badge-subtle-info",
		"badge badge-subtle-primary",
		"badge badge-subtle-success",
	},
	// Text color CSS classes (for headings / dots; TextColor)
	{
		"text-secondary",
		"text-info",
		"text-primary",
		"text-success",
	},
}

// BadgeColor returns the CSS classes for the badge display of the TaskState.
func (s TaskState) BadgeColor() string {
	if s >= TaskState(len(taskStateNames[1])) {
		return taskStateNames[1][TaskStateUnknown]
	}
	return taskStateNames[1][s]
}

// TextColor returns the CSS class for the text color of the TaskState.
func (s TaskState) TextColor() string {
	if s >= TaskState(len(taskStateNames[2])) {
		return taskStateNames[2][TaskStateUnknown]
	}
	return taskStateNames[2][s]
}

// =============================================================================
// TaskAction
// =============================================================================
const (
	TaskActionUnknown TaskAction = iota
	TaskActionAddExperiment
	TaskActionAddMetric
	TaskActionAddTestcase
)

var taskActionNames = [][]string{
	// Slugs (parse / string representation)
	{
		"unknown",
		"experiment",
		"metric",
		"testcase",
	},
	// Alert body copy (AlertText)
	{
		"The next task action is unknown.",
		"Create an experiment to complete the task setup.",
		"Define metrics for reviewers to provide feedback.",
		"Add test cases to help evaluate the task's performance.",
	},
	// In-page anchor fragments (ButtonLink)
	{
		"",
		"#task-experiments",
		"#task-metrics",
		"#task-testcases",
	},
	// Button labels (ButtonText)
	{
		"",
		"Create Experiment",
		"Add Metric",
		"Add Test Case",
	},
}

// AlertText returns the text that will be displayed in an alert instructing
// users of what is required to complete the task setup.
func (a TaskAction) AlertText() string {
	if a >= TaskAction(len(taskActionNames[1])) {
		return taskActionNames[1][TaskActionUnknown]
	}
	return taskActionNames[1][a]
}

// ButtonLink returns the anchor link to the appropriate section where
// users may complete the required action.
func (a TaskAction) ButtonLink() string {
	if a >= TaskAction(len(taskActionNames[2])) {
		return taskActionNames[2][TaskActionUnknown]
	}
	return taskActionNames[2][a]
}

// ButtonText returns the text that will be displayed on the button inside the alert.
func (a TaskAction) ButtonText() string {
	if a >= TaskAction(len(taskActionNames[3])) {
		return taskActionNames[3][TaskActionUnknown]
	}
	return taskActionNames[3][a]
}
