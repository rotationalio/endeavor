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

	// The terminator is used to determine the last value of the enum. It should be
	// the last value in the list and is automatically incremented when enums are
	// added above it.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	taskStatusTerminator
)

var taskStatusNames = [6][2]string{
	{"unknown", "muted"},
	{"created", "info"},
	{"running", "primary"},
	{"completed", "success"},
	{"failed", "danger"},
	{"cancelled", "secondary"},
}

// ParseTaskStatus parses the given value into a TaskStatus.
func ParseTaskStatus(s any) (TaskStatus, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return TaskStatusUnknown, nil
		}

		for i, name := range taskStatusNames {
			if name[0] == s {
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
		return taskStatusNames[0][0]
	}
	return taskStatusNames[s][0]
}

func (s TaskStatus) BadgeColor() string {
	if s >= taskStatusTerminator {
		return taskStatusNames[0][1]
	}
	return taskStatusNames[s][1]
}

func (s TaskStatus) Uint8() uint8 {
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

//===========================================================================
// Database Interaction
//===========================================================================

func (s *TaskStatus) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*s, err = ParseTaskStatus(x)
		return err
	case []byte:
		*s, err = ParseTaskStatus(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into a task status", src)
}

func (s TaskStatus) Value() (driver.Value, error) {
	return s.String(), nil
}
