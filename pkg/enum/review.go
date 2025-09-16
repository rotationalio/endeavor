package enum

type ReviewStatus uint8

const (
	ReviewStatusUnknown ReviewStatus = iota
	ReviewStatusInvited
	ReviewStatusStarted
	ReviewStatusInProgress
	ReviewStatusCompleted
	ReviewStatusArchived
)
