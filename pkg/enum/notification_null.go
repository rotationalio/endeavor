package enum

// NOTE: NullNotificationReference is in this file because enumify raises an
// error when it is in notification.go

import (
	"database/sql/driver"
	"fmt"
)

// NullNotificationReference is a nullable NotificationReference for SQL.
type NullNotificationReference struct {
	NotificationReference NotificationReference
	Valid                 bool
}

func (n *NullNotificationReference) Scan(src any) (err error) {
	if src == nil {
		n.NotificationReference, n.Valid = NotificationReferenceUnknown, false
		return nil
	}

	switch x := src.(type) {
	case string:
		if n.NotificationReference, err = ParseNotificationReference(x); err != nil {
			n.Valid = false
			return err
		}
	case []byte:
		if n.NotificationReference, err = ParseNotificationReference(string(x)); err != nil {
			n.Valid = false
			return err
		}
	default:
		return fmt.Errorf("cannot scan %T into NullNotificationReference", src)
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
