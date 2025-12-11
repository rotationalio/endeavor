package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// TaskState represents the current state of a task (e.g. draft, experimenting, deployed).
// It is used in place of TaskStatus (located in enum/status.go) which is currently used to set
// the status of other resources such as generations and runs.
type TaskState uint8

const (
	TaskStateUnknown TaskState = iota
	TaskStateDraft
	TaskStateExperimenting
	TaskStateDeployed
	taskStateTerminator
)

var taskStateNames = [4][3]string{
	{"unknown", "badge rounded-pill badge-subtle-secondary", "text-secondary"},
	{"draft", "badge rounded-pill badge-subtle-info", "text-info"},
	{"experimenting", "badge rounded-pill badge-subtle-primary", "text-primary"},
	{"deployed", "badge rounded-pill badge-subtle-success", "text-success"},
}

func ParseTaskState(s any) (TaskState, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return TaskStateUnknown, nil
		}

		for i, name := range taskStateNames {
			if name[0] == s {
				return TaskState(i), nil
			}
		}
		return TaskStateUnknown, fmt.Errorf("invalid task state: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return TaskStateUnknown, fmt.Errorf("cannot parse %v to task state", v)
		}
		return TaskState(uint8(v)), nil
	case uint8:
		return TaskState(v), nil
	case TaskState:
		return v, nil
	default:
		return TaskStateUnknown, fmt.Errorf("cannot parse %T to task state", s)
	}
}

func (s TaskState) names() [3]string {
	switch {
	case s < taskStateTerminator:
		return taskStateNames[s]
	default:
		return taskStateNames[0]
	}
}

// Return string representation of the TaskState.
func (s TaskState) String() string {
	return s.names()[0]
}

// BadgeColors returns the CSS classes for the badge display of the TaskState.
func (s TaskState) BadgeColor() string {
	return s.names()[1]
}

// TextColor returns the CSS class the for text color of the TaskState.
func (s TaskState) TextColor() string {
	return s.names()[2]
}

func (s TaskState) Uint8() uint8 {
	return uint8(s)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (s TaskState) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

func (s *TaskState) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *s, err = ParseTaskState(v); err != nil {
		return err
	}

	return nil
}

//===========================================================================
// Database Interaction
//===========================================================================

func (s *TaskState) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*s, err = ParseTaskState(x)
		return err
	}
	return fmt.Errorf("cannot scan %T into a task state", src)
}

func (s TaskState) Value() (driver.Value, error) {
	return s.String(), nil
}
