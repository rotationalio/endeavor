package enum

import (
	"encoding/json"
	"fmt"
	"strings"
)

type ExperimentStatus uint8

const (
	ExperimentStatusUnknown ExperimentStatus = iota
	ExperimentStatusDraft
	ExperimentStatusReady
	ExperimentStatusActive
	ExperimentStatusArchived
)

var experimentStatusStrings = map[string]ExperimentStatus{
	"unknown":  ExperimentStatusUnknown,
	"draft":    ExperimentStatusDraft,
	"ready":    ExperimentStatusReady,
	"active":   ExperimentStatusActive,
	"archived": ExperimentStatusArchived,
}

// ParseExperimentStatus converts a string or numeric value to an ExperimentStatus.
func ParseExperimentStatus(s any) (ExperimentStatus, error) {
	switch v := s.(type) {
	case string:
		s = strings.ToLower(v)
		if s == "" {
			return ExperimentStatusUnknown, nil
		}

		if es, ok := experimentStatusStrings[v]; ok {
			return es, nil
		}
		return ExperimentStatusUnknown, fmt.Errorf("invalid experiment status: %q", s)
	case uint8:
		return ExperimentStatus(v), nil
	case ExperimentStatus:
		return v, nil
	default:
		return ExperimentStatusUnknown, fmt.Errorf("cannot parse %T to ExperimentStatus", s)
	}
}

// String returns the string representation of the ExperimentStatus.
func (s ExperimentStatus) String() string {
	switch s {
	case ExperimentStatusDraft:
		return "draft"
	case ExperimentStatusReady:
		return "ready"
	case ExperimentStatusActive:
		return "active"
	case ExperimentStatusArchived:
		return "archived"
	default:
		return "unknown"
	}
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (e ExperimentStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(e.String())
}

func (e *ExperimentStatus) UnmarshalJSON(data []byte) (err error) {
	var s string
	if err = json.Unmarshal(data, &s); err != nil {
		return err
	}

	if *e, err = ParseExperimentStatus(s); err != nil {
		return err
	}
	return nil
}

//============================================================================
// Template Utilities
//============================================================================

type ExperimentStatusColor string

const (
	ExperimentStatusColorInfo      ExperimentStatusColor = "info"
	ExperimentStatusColorPrimary   ExperimentStatusColor = "primary"
	ExperimentStatusColorSuccess   ExperimentStatusColor = "success"
	ExperimentStatusColorSecondary ExperimentStatusColor = "secondary"
	ExperimentStatusColorWarning   ExperimentStatusColor = "warning"
)

var experimentStatusColorStrings = map[ExperimentStatus]ExperimentStatusColor{
	ExperimentStatusDraft:    ExperimentStatusColorInfo,
	ExperimentStatusReady:    ExperimentStatusColorPrimary,
	ExperimentStatusActive:   ExperimentStatusColorSuccess,
	ExperimentStatusArchived: ExperimentStatusColorSecondary,
}

func ExperimentBadgeColor(s string) (ExperimentStatusColor, error) {
	if s == "" {
		return ExperimentStatusColorWarning, nil
	}

	e, err := ParseExperimentStatus(s)
	if err != nil {
		return ExperimentStatusColorWarning, err
	}

	if c, ok := experimentStatusColorStrings[e]; ok {
		return c, nil
	}

	return ExperimentStatusColorWarning, fmt.Errorf("invalid experiment status: %q", s)
}
