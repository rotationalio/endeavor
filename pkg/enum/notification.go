package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

type NotificationSubject uint8
type NotificationType uint8

const (
	NotificationSubjectUnknown NotificationSubject = iota
	NotificationSubjectAgent
	NotificationSubjectTask
	NotificationSubjectExperiment
	notificationSubjectTerminator
)

const (
	NotificationTypeUnknown NotificationType = iota
	NotificationTypeReviewRequest
	NotificationTypeReviewResponse
	NotificationTypeReviewAccepted
	NotificationTypeReviewRejected
	notificationTypeTerminator
)

var notificationSubjectNames = [4]string{
	"unknown",
	"agent",
	"task",
	"experiment",
}

// Notification type names and icons for front end display, associated to types by index.
var notificationTypeNames = [5][2]string{
	{"unknown", "far fa-fw fa-question-circle"},
	{"review request", "far fa-fw fa-envelope"},
	{"review response", "fas fa-fw fa-reply"},
	{"review accepted", "far fa-fw fa-check-circle"},
	{"review rejected", "far fa-fw fa-times-circle"},
}

//===========================================================================
// NotificationSubject Parsing
//===========================================================================

func ParseNotificationSubject(s any) (NotificationSubject, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return NotificationSubjectUnknown, nil
		}

		for i, name := range notificationSubjectNames {
			if name[0] == s {
				return NotificationSubject(i), nil
			}
		}

		return NotificationSubjectUnknown, fmt.Errorf("invalid notification subject: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return NotificationSubjectUnknown, fmt.Errorf("cannot parse %v to notification subject", v)
		}
		return NotificationSubject(uint8(v)), nil
	case uint8:
		return NotificationSubject(v), nil
	case NotificationSubject:
		return v, nil
	default:
		return NotificationSubjectUnknown, fmt.Errorf("cannot parse %T to notification subject", s)
	}
}

func (n NotificationSubject) names() string {
	switch {
	case n < notificationSubjectTerminator:
		return notificationSubjectNames[n]
	default:
		return notificationSubjectNames[NotificationSubjectUnknown]
	}
}

// Return string representation of the NotificationSubject.
func (n NotificationSubject) String() string {
	return n.names()
}

// Return the uint8 value of the NotificationSubject.
func (n NotificationSubject) Uint8() uint8 {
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

func (n NotificationType) names() [2]string {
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

// Return the uint8 value of the NotificationType.
func (n NotificationType) Uint8() uint8 {
	return uint8(n)
}

//============================================================================
// NotificationSubject JSON Serialization and Deserialization
//============================================================================

func (n NotificationSubject) MarshalJSON() ([]byte, error) {
	return json.Marshal(n.String())
}

func (n *NotificationSubject) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *n, err = ParseNotificationSubject(v); err != nil {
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
// NotificationSubject Database Interaction
//===========================================================================

func (n *NotificationSubject) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*n, err = ParseNotificationSubject(x)
		return err
	case []byte:
		*n, err = ParseNotificationSubject(string(x))
		return err
	}
	return fmt.Errorf("cannot scan %T into a notification subject", src)
}

func (n NotificationSubject) Value() (driver.Value, error) {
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
