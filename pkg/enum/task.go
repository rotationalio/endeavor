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
type TaskAction uint8

const (
	TaskStateUnknown TaskState = iota
	TaskStateDraft
	TaskStateExperimenting
	TaskStateDeployed
	taskStateTerminator
)

const (
	TaskActionUnknown TaskAction = iota
	TaskActionAddExperiment
	TaskActionAddMetric
	TaskActionAddTestcase
	taskActionTerminator
)

var taskStateNames = [4][3]string{
	{"unknown", "badge badge-subtle-secondary", "text-secondary"},
	{"draft", "badge badge-subtle-info", "text-info"},
	{"experimenting", "badge badge-subtle-primary", "text-primary"},
	{"deployed", "badge badge-subtle-success", "text-success"},
}

var taskActionNames = [4][4]string{
	{"unknown", "The next task action is unknown.", "", ""},
	{"experiment", "Create an experiment to complete the task setup.", "#task-experiments", "Create Experiment"},
	{"metric", "Define metrics for reviewers to provide feedback.", "#task-metrics", "Add Metric"},
	{"testcase", "Add test cases to help evaluate the task's performance.", "#task-testcases", "Add Test Case"},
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

// TextColor returns the CSS class for the text color of the TaskState.
func (s TaskState) TextColor() string {
	return s.names()[2]
}

func (s TaskState) Uint8() uint8 {
	return uint8(s)
}

func ParseTaskAction(s any) (TaskAction, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return TaskActionUnknown, nil
		}

		for i, action := range taskActionNames {
			if action[0] == s {
				return TaskAction(i), nil
			}
		}
		return TaskActionUnknown, fmt.Errorf("invalid task action: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return TaskActionUnknown, fmt.Errorf("cannot parse %v to task action", v)
		}
		return TaskAction(uint8(v)), nil
	case uint8:
		return TaskAction(v), nil
	case TaskAction:
		return v, nil
	default:
		return TaskActionUnknown, fmt.Errorf("cannot parse %T to task action", s)
	}
}

func (a TaskAction) names() [4]string {
	switch {
	case a < taskActionTerminator:
		return taskActionNames[a]
	default:
		return taskActionNames[0]
	}
}

func (a TaskAction) String() string {
	return a.names()[0]
}

// AlertText returns the text that will be displayed in an alert instructing
// users of what is required to complete the task setup.
func (a TaskAction) AlertText() string {
	return a.names()[1]
}

// ButtonLink returns the anchor link to the appropriate section where
// users may complete the required action.
func (a TaskAction) ButtonLink() string {
	return a.names()[2]
}

// ButtonText returns the text that will be displayed on the button inside the alert.
func (a TaskAction) ButtonText() string {
	return a.names()[3]
}

func (a TaskAction) Uint8() uint8 {
	return uint8(a)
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

func (a TaskAction) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.String())
}

func (a *TaskAction) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *a, err = ParseTaskAction(v); err != nil {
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
