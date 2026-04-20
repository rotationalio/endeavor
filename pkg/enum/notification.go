package enum

//go:generate enumify

import (
	"fmt"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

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
	"agents",
	"tasks",
	"experiments",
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
	// Short descriptions for UI / notifications
	{
		"Unknown notification type.",
		"You have been invited to review an experiment.",
		"You have responded to a review request.",
		"Your review has been accepted.",
		"Your review has been rejected.",
	},
}

// TitleCase returns title case English for the NotificationReference string.
func (n NotificationReference) TitleCase() string {
	s := notificationReferenceNames[NotificationReferenceUnknown]
	if n < NotificationReference(len(notificationReferenceNames)) {
		s = notificationReferenceNames[n]
	}
	return cases.Title(language.English).String(s)
}

// Icon returns the Font Awesome icon class for the NotificationType.
func (n NotificationType) Icon() string {
	if n >= NotificationType(len(notificationTypeNames[1])) {
		return notificationTypeNames[1][NotificationTypeUnknown]
	}
	return notificationTypeNames[1][n]
}

// Message returns a short human readable description for the NotificationType.
func (n NotificationType) Message() string {
	if n >= NotificationType(len(notificationTypeNames[2])) {
		return notificationTypeNames[2][NotificationTypeUnknown]
	}
	return notificationTypeNames[2][n]
}

// TitleCase returns title case English for the NotificationType string (underscores to spaces).
func (n NotificationType) TitleCase() string {
	s := notificationTypeNames[0][NotificationTypeUnknown]
	if n < NotificationType(len(notificationTypeNames[0])) {
		s = notificationTypeNames[0][n]
	}
	s = strings.ReplaceAll(s, "_", " ")
	return cases.Title(language.English).String(s)
}

// NotificationTitle composes a display title from reference and type.
func NotificationTitle(notificationReference NotificationReference, notificationType NotificationType) string {
	if notificationReference == NotificationReferenceUnknown || notificationType == NotificationTypeUnknown {
		return ""
	}

	nref := notificationReference.TitleCase()
	ntype := notificationType.TitleCase()

	return fmt.Sprintf("%s %s", nref, ntype)
}
