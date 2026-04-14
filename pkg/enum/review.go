package enum

//go:generate enumify -names reviewStatusNames

type ReviewStatus uint8

const (
	ReviewStatusUnknown ReviewStatus = iota
	ReviewStatusInvited
	ReviewStatusStarted
	ReviewStatusInProgress
	ReviewStatusCompleted
	ReviewStatusArchived
)

var reviewStatusNames = [][]string{
	// Names (parse / string representation)
	{
		"unknown",
		"invited",
		"started",
		"in progress",
		"completed",
		"archived",
	},
	// Badge color tokens (Bootstrap subtle palette)
	{
		"muted",
		"info",
		"info",
		"primary",
		"success",
		"secondary",
	},
}

// BadgeColor returns the CSS class for the badge display of this ReviewStatus.
func (s ReviewStatus) BadgeColor() string {
	if s >= ReviewStatus(len(reviewStatusNames[1])) {
		return reviewStatusNames[1][ReviewStatusUnknown]
	}
	return reviewStatusNames[1][s]
}
