package enum

import (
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

	// The terminator is used to determine the last value of the enum. It should be
	// the last value in the list and is automatically incremented when enums are
	// added above it.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	taskStatusTerminator
)

var taskStatusNames = []string{"unknown", "created", "running", "completed", "failed", "cancelled"}

// ParseTaskStatus parses the given value into a TaskStatus.
func ParseTaskStatus(s any) (TaskStatus, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return TaskStatusUnknown, nil
		}

		for i, name := range taskStatusNames {
			if name == s {
				return TaskStatus(i), nil
			}
		}

		return TaskStatusUnknown, fmt.Errorf("invalid task status: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return TaskStatusUnknown, fmt.Errorf("cannot parse %v to TaskStatus", v)
		}
		return TaskStatus(uint8(v)), nil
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
	if s >= taskStatusTerminator {
		return taskStatusNames[0]
	}
	return taskStatusNames[s]
}

func (s TaskStatus) Value() uint8 {
	return uint8(s)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m TaskStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *TaskStatus) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *m, err = ParseTaskStatus(v); err != nil {
		return err
	}
	return nil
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
