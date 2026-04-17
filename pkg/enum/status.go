package enum

//go:generate enumify -names taskStatusNames

// TODO: This is confusing because we also have Tasks, but it's supposed to refer to
// the status of an asynchronous task, not a Task in the context of an Experiment.
type TaskStatus uint8

const (
	TaskStatusUnknown TaskStatus = iota
	TaskStatusCreated
	TaskStatusRunning
	TaskStatusCompleted
	TaskStatusFailed
	TaskStatusCanceled
)

// Task status names and colors for front-end display, associated to statuses by index.
var taskStatusNames = [][]string{
	// Names (parse / string representation)
	{
		"unknown",
		"created",
		"running",
		"completed",
		"failed",
		"canceled",
	},
	// Colors
	{
		"muted",
		"info",
		"primary",
		"success",
		"danger",
		"secondary",
	},
}

// BadgeColor returns the CSS class for the badge display of this TaskStatus.
func (s TaskStatus) BadgeColor() string {
	if s >= TaskStatus(len(taskStatusNames[1])) {
		return taskStatusNames[1][TaskStatusUnknown]
	}
	return taskStatusNames[1][s]
}
