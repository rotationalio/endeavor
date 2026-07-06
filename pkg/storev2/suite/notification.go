package suite

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/ulid"
)

// NewNotification returns a notification row for conformance tests.
func NewNotification() *models.Notification {
	return &models.Notification{
		SenderID:    ulid.NullULID{ULID: UserAID, Valid: true},
		RecipientID: UserBID,
		Type:        enum.NotificationTypeReviewRequest,
		Title:       "Test Title",
		Message:     "Test Message",
		IsRead:      false,
		ReferenceType: enum.NullNotificationReference{
			NotificationReference: enum.NotificationReferenceExperiment,
			Valid:                 true,
		},
		ReferenceID: ulid.NullULID{ULID: ExperimentID, Valid: true},
	}
}

// UpdateNotification mutates a notification row for update roundtrip tests.
func UpdateNotification(n *models.Notification) {
	n.IsRead = true
}
