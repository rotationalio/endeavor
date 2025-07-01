package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

type TaskType uint8

const (
	TaskUnknown TaskType = iota
	TaskCustom
	TaskClassification
	TaskGeneration
	TaskQuestionAnswering
	TaskSummarization
	TaskTranslation
)

var taskTypeStrings = map[string]TaskType{
	"unknown":            TaskUnknown,
	"custom":             TaskCustom,
	"classification":     TaskClassification,
	"generation":         TaskGeneration,
	"question-answering": TaskQuestionAnswering,
	"summarization":      TaskSummarization,
	"translation":        TaskTranslation,
}

func ParseTaskType(s any) (TaskType, error) {
	switch v := s.(type) {
	case string:
		s = strings.ToLower(v)
		if s == "" {
			return TaskUnknown, nil
		}

		if tt, ok := taskTypeStrings[v]; ok {
			return tt, nil
		}
		return TaskUnknown, fmt.Errorf("invalid task type: %q", s)
	case uint8:
		return TaskType(v), nil
	case TaskType:
		return v, nil
	default:
		return TaskUnknown, fmt.Errorf("cannot parse %T to TaskType", s)
	}
}

// String returns the string representation of the TaskType.
func (t TaskType) String() string {
	switch t {
	case TaskCustom:
		return "custom"
	case TaskClassification:
		return "classification"
	case TaskGeneration:
		return "generation"
	case TaskQuestionAnswering:
		return "question-answering"
	case TaskSummarization:
		return "summarization"
	case TaskTranslation:
		return "translation"
	default:
		return "unknown"
	}
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m TaskType) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *TaskType) UnmarshalJSON(data []byte) (err error) {
	var s string
	if err = json.Unmarshal(data, &s); err != nil {
		return err
	}

	if *m, err = ParseTaskType(s); err != nil {
		return err
	}
	return nil
}

//============================================================================
// Database Interactions
//============================================================================

func (d *TaskType) Scan(src any) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*d, err = ParseTaskType(x)
		return err
	case []byte:
		*d, err = ParseTaskType(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into TaskType", src)
}

func (d TaskType) Value() (driver.Value, error) {
	return d.String(), nil
}

//============================================================================
// Template Helpers
//============================================================================

type TaskIcon string

const (
	TaskIconUnknown           TaskIcon = "far fa-fw fa-question-circle"
	TaskIconCustom            TaskIcon = "fas fa-fw fa-cog"
	TaskIconClassification    TaskIcon = "fas fa-fw fa-tags"
	TaskIconGeneration        TaskIcon = "far fa-fw fa-comment-dots"
	TaskIconQuestionAnswering TaskIcon = "far fa-fw fa-comments"
	TaskIconSummarization     TaskIcon = "fas fa-fw fa-list"
	TaskIconTranslation       TaskIcon = "fas fa-fw fa-language"
)

var taskIconStrings = map[TaskType]TaskIcon{
	TaskUnknown:           TaskIconUnknown,
	TaskCustom:            TaskIconCustom,
	TaskClassification:    TaskIconClassification,
	TaskGeneration:        TaskIconGeneration,
	TaskQuestionAnswering: TaskIconQuestionAnswering,
	TaskSummarization:     TaskIconSummarization,
	TaskTranslation:       TaskIconTranslation,
}

func TaskTypeIcon(t string) (TaskIcon, error) {
	tt, err := ParseTaskType(t)
	if err != nil {
		return TaskIconUnknown, err
	}

	if icon, ok := taskIconStrings[tt]; ok {
		return icon, nil
	}

	return TaskIconUnknown, fmt.Errorf("invalid task type: %q", t)
}
