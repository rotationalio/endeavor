package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// TODO: This is confusing because we also have Tasks, but it's supposed to refer to
// the status of an asynchronous task, not a Task in the context of an Experiment.
type TaskStatus uint8

const (
	TaskStatusUnknown TaskStatus = iota
	TaskStatusCreated
	TaskStatusRunning
	TaskStatusCompleted
	TaskStatusFailed
	TaskStatusCancelled
)

var taskStatusStrings = map[string]TaskStatus{
	"unknown":   TaskStatusUnknown,
	"created":   TaskStatusCreated,
	"running":   TaskStatusRunning,
	"completed": TaskStatusCompleted,
	"failed":    TaskStatusFailed,
	"cancelled": TaskStatusCancelled,
}

// ParseTaskStatus parses the given value into a TaskStatus.
func ParseTaskStatus(s any) (TaskStatus, error) {
	switch v := s.(type) {
	case string:
		s = strings.ToLower(v)
		if s == "" {
			return TaskStatusUnknown, nil
		}

		if ts, ok := taskStatusStrings[v]; ok {
			return ts, nil
		}
		return TaskStatusUnknown, fmt.Errorf("invalid task status: %q", s)
	case uint8:
		return TaskStatus(v), nil
	case TaskStatus:
		return v, nil
	default:
		return TaskStatusUnknown, fmt.Errorf("cannot parse %T to TaskStatus", s)
	}
}

// String returns the string representation of the TaskStatus.
func (s TaskStatus) String() string {
	switch s {
	case TaskStatusCreated:
		return "created"
	case TaskStatusRunning:
		return "running"
	case TaskStatusCompleted:
		return "completed"
	case TaskStatusFailed:
		return "failed"
	case TaskStatusCancelled:
		return "cancelled"
	default:
		return "unknown"
	}
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m TaskStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *TaskStatus) UnmarshalJSON(data []byte) (err error) {
	var s string
	if err = json.Unmarshal(data, &s); err != nil {
		return err
	}

	if *m, err = ParseTaskStatus(s); err != nil {
		return err
	}
	return nil
}

//============================================================================
// Database Interactions
//============================================================================

func (d *TaskStatus) Scan(src any) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*d, err = ParseTaskStatus(x)
		return err
	case []byte:
		*d, err = ParseTaskStatus(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into TaskStatus", src)
}

func (d TaskStatus) Value() (driver.Value, error) {
	return d.String(), nil
}

//============================================================================
// Template Utilities
//============================================================================

type TaskStatusColor string

const (
	TaskStatusColorInfo      TaskStatusColor = "info"
	TaskStatusColorPrimary   TaskStatusColor = "primary"
	TaskStatusColorSuccess   TaskStatusColor = "success"
	TaskStatusColorDanger    TaskStatusColor = "danger"
	TaskStatusColorSecondary TaskStatusColor = "secondary"
)

var taskStatusColorStrings = map[TaskStatus]TaskStatusColor{
	TaskStatusCreated:   TaskStatusColorInfo,
	TaskStatusRunning:   TaskStatusColorPrimary,
	TaskStatusCompleted: TaskStatusColorSuccess,
	TaskStatusFailed:    TaskStatusColorDanger,
	TaskStatusCancelled: TaskStatusColorSecondary,
}

func BadgeColor(s string) (TaskStatusColor, error) {
	if s == "" {
		return TaskStatusColorSecondary, nil
	}

	t, err := ParseTaskStatus(s)
	if err != nil {
		return TaskStatusColorSecondary, err
	}

	if c, ok := taskStatusColorStrings[t]; ok {
		return c, nil
	}
	return TaskStatusColorSecondary, fmt.Errorf("invalid task status: %q", s)
}
