package enum

//go:generate enumify -names experimentStatusNames

type ExperimentStatus uint8

const (
	ExperimentStatusUnknown ExperimentStatus = iota
	ExperimentStatusDraft
	ExperimentStatusReady
	ExperimentStatusActive
	ExperimentStatusReview
	ExperimentStatusCompleted
	ExperimentStatusError
	ExperimentStatusArchived
)

// Experiment status names and colors for front-end display, associated to statuses by index.
var experimentStatusNames = [][]string{
	// Names (parse / string representation)
	{
		"unknown",
		"draft",
		"ready",
		"active",
		"review",
		"completed",
		"error",
		"archived",
	},
	// Badge color tokens (Bootstrap subtle palette)
	{
		"secondary",
		"info",
		"primary",
		"success",
		"primary",
		"success",
		"danger",
		"secondary",
	},
}

func (s ExperimentStatus) Color() string {
	if s >= ExperimentStatus(len(experimentStatusNames[0])) {
		return experimentStatusNames[1][0]
	}
	return experimentStatusNames[1][s]
}
