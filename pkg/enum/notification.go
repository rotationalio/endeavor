package enum

//go:generate enumify

type NotificationReference uint8

type NotificationType uint8

// =============================================================================
// NotificationReference
// =============================================================================
const (
	NotificationReferenceUnknown NotificationReference = iota
	NotificationReferenceAgent
	NotificationReferenceTask
	NotificationReferenceExperiment
)

var notificationReferenceNames = []string{
	"unknown",
	"agent",
	"task",
	"experiment",
}

// =============================================================================
// NotificationType
// =============================================================================
const (
	NotificationTypeUnknown NotificationType = iota
	NotificationTypeReviewRequest
	NotificationTypeReviewResponse
	NotificationTypeReviewAccepted
	NotificationTypeReviewRejected
)

// Notification type names and icons for front end display, associated to types by index.
var notificationTypeNames = [][]string{
	// Names (parse / string representation)
	{
		"unknown",
		"review_request",
		"review_response",
		"review_accepted",
		"review_rejected",
	},
	// Font Awesome icon classes (full class strings)
	{
		"far fa-fw fa-question-circle",
		"far fa-fw fa-envelope",
		"fas fa-fw fa-reply",
		"far fa-fw fa-check-circle",
		"far fa-fw fa-times-circle",
	},
}

// Icon returns the Font Awesome icon class for the NotificationType.
func (n NotificationType) Icon() string {
	if n >= NotificationType(len(notificationTypeNames[1])) {
		return notificationTypeNames[1][NotificationTypeUnknown]
	}
	return notificationTypeNames[1][n]
}
