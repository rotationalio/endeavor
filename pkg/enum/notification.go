package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type NotificationReference uint8
type NotificationType uint8

type NullNotificationReference struct {
	NotificationReference NotificationReference
	Valid                 bool
}

const (
	NotificationReferenceUnknown NotificationReference = iota
	NotificationReferenceAgent
	NotificationReferenceTask
	NotificationReferenceExperiment
	notificationReferenceTerminator
)

const (
	NotificationTypeUnknown NotificationType = iota
	NotificationTypeReviewRequest
	NotificationTypeReviewResponse
	NotificationTypeReviewAccepted
	NotificationTypeReviewRejected
	notificationTypeTerminator
)

var notificationReferenceNames = [4]string{
	"unknown",
	"agents",
	"tasks",
	"experiments",
}

// Notification type names and icons for front end display, associated to types by index.
var notificationTypeNames = [5][3]string{
	{"unknown", "far fa-fw fa-question-circle", "Unknown notification type."},
	{"review_request", "far fa-fw fa-envelope", "You have been invited to review an experiment."},
	{"review_response", "fas fa-fw fa-reply", "You have responded to a review request."},
	{"review_accepted", "far fa-fw fa-check-circle", "Your review has been accepted."},
	{"review_rejected", "far fa-fw fa-times-circle", "Your review has been rejected."},
}

//===========================================================================
// NotificationReference Parsing
//===========================================================================

func ParseNotificationReference(s any) (NotificationReference, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return NotificationReferenceUnknown, nil
		}

		for i, name := range notificationReferenceNames {
			if name == s {
				return NotificationReference(i), nil
			}
		}

		return NotificationReferenceUnknown, fmt.Errorf("invalid notification reference: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return NotificationReferenceUnknown, fmt.Errorf("cannot parse %v to notification reference", v)
		}
		return NotificationReference(uint8(v)), nil
	case uint8:
		return NotificationReference(v), nil
	case NotificationReference:
		return v, nil
	default:
		return NotificationReferenceUnknown, fmt.Errorf("cannot parse %T to notification reference", s)
	}
}

func (n NotificationReference) names() string {
	switch {
	case n < notificationReferenceTerminator:
		return notificationReferenceNames[n]
	default:
		return notificationReferenceNames[NotificationReferenceUnknown]
	}
}

// Return string representation of the NotificationReference.
func (n NotificationReference) String() string {
	return n.names()
}

// Return the title case for the NotificationReference.
func (n NotificationReference) TitleCase() string {
	nref := n.names()
	return cases.Title(language.English).String(nref)
}

// Return the uint8 value of the NotificationReference.
func (n NotificationReference) Uint8() uint8 {
	return uint8(n)
}

//===========================================================================
// NotificationType Parsing
//===========================================================================

func ParseNotificationType(s any) (NotificationType, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return NotificationTypeUnknown, nil
		}

		for i, name := range notificationTypeNames {
			if name[0] == s {
				return NotificationType(i), nil
			}
		}

		return NotificationTypeUnknown, fmt.Errorf("invalid notification type: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return NotificationTypeUnknown, fmt.Errorf("cannot parse %v to notification type", v)
		}
		return NotificationType(uint8(v)), nil
	case uint8:
		return NotificationType(v), nil
	case NotificationType:
		return v, nil
	default:
		return NotificationTypeUnknown, fmt.Errorf("cannot parse %T to notification type", s)
	}
}

func (n NotificationType) names() [3]string {
	switch {
	case n < notificationTypeTerminator:
		return notificationTypeNames[n]
	default:
		return notificationTypeNames[0]
	}
}

// Return string representation of the NotificationType.
func (n NotificationType) String() string {
	return n.names()[0]
}

// Return the icon for the NotificationType.
func (n NotificationType) Icon() string {
	return n.names()[1]
}

// Return the message for the NotificationType.
func (n NotificationType) Message() string {
	return n.names()[2]
}

// Return the uint8 value of the NotificationType.
func (n NotificationType) Uint8() uint8 {
	return uint8(n)
}

// Return the title case for the NotificationType.
func (n NotificationType) TitleCase() string {
	ntype := strings.ReplaceAll(n.String(), "_", " ")
	return cases.Title(language.English).String(ntype)
}

//============================================================================
// NotificationReference JSON Serialization and Deserialization
//============================================================================

func (n NotificationReference) MarshalJSON() ([]byte, error) {
	return json.Marshal(n.String())
}

func (n *NotificationReference) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *n, err = ParseNotificationReference(v); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// NotificationType JSON Serialization and Deserialization
//============================================================================

func (n NotificationType) MarshalJSON() ([]byte, error) {
	return json.Marshal(n.String())
}

func (n *NotificationType) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *n, err = ParseNotificationType(v); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// NotificationReference Database Interaction
//===========================================================================

func (n *NotificationReference) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*n, err = ParseNotificationReference(x)
		return err
	case []byte:
		*n, err = ParseNotificationReference(string(x))
		return err
	}
	return fmt.Errorf("cannot scan %T into a notification reference", src)
}

func (n NotificationReference) Value() (driver.Value, error) {
	return n.String(), nil
}

//===========================================================================
// NotificationType Database Interaction
//===========================================================================

func (n *NotificationType) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*n, err = ParseNotificationType(x)
		return err
	case []byte:
		*n, err = ParseNotificationType(string(x))
		return err
	}
	return fmt.Errorf("cannot scan %T into a notification type", src)
}

func (n NotificationType) Value() (driver.Value, error) {
	return n.String(), nil
}

func (n *NullNotificationReference) Scan(src interface{}) (err error) {
	if src == nil {
		n.NotificationReference, n.Valid = NotificationReferenceUnknown, false
		return nil
	}

	if err = n.NotificationReference.Scan(src); err != nil {
		n.Valid = false
		return err
	}

	n.Valid = true
	return nil
}

func (n NullNotificationReference) Value() (driver.Value, error) {
	if !n.Valid {
		return nil, nil
	}
	return n.NotificationReference.Value()
}

// Return the title for a notification displayed in the UI.
func NotificationTitle(notificationReference NotificationReference, notificationType NotificationType) string {
	if notificationReference == NotificationReferenceUnknown || notificationType == NotificationTypeUnknown {
		return ""
	}

	nref := notificationReference.TitleCase()

	ntype := notificationType.TitleCase()

	return fmt.Sprintf("%s %s", nref, ntype)
}
