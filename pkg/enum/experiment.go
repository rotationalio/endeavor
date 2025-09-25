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
	ExperimentStatusReview
	ExperimentStatusCompleted
	ExperimentStatusError
	ExperimentStatusArchived

	// The terminator is used to determine the last value of the enum. It should be
	// the last value in the list and is automatically incremented when enums are
	// added above it.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	experimentStatusTerminator
)

var experimentStatusNames = [8]string{
	"unknown", "draft", "ready", "active", "review", "completed", "error", "archived",
}

// ParseExperimentStatus converts a string or numeric value to an ExperimentStatus.
func ParseExperimentStatus(s any) (ExperimentStatus, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return ExperimentStatusUnknown, nil
		}

		for i, name := range experimentStatusNames {
			if name == s {
				return ExperimentStatus(i), nil
			}
		}

		return ExperimentStatusUnknown, fmt.Errorf("invalid experiment status: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return ExperimentStatusUnknown, fmt.Errorf("cannot parse %v to ExperimentStatus", v)
		}
		return ExperimentStatus(uint8(v)), nil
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
	if s >= experimentStatusTerminator {
		return experimentStatusNames[0]
	}
	return experimentStatusNames[s]
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (e ExperimentStatus) MarshalJSON() ([]byte, error) {
	return json.Marshal(e.String())
}

func (e *ExperimentStatus) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *e, err = ParseExperimentStatus(v); err != nil {
		return err
	}
	return nil
}

func (e ExperimentStatus) Value() uint8 {
	return uint8(e)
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

func ExperimentBadgeColor(s ExperimentStatus) (ExperimentStatusColor, error) {
	e, err := ParseExperimentStatus(s)
	if err != nil {
		return ExperimentStatusColorWarning, err
	}

	if c, ok := experimentStatusColorStrings[e]; ok {
		return c, nil
	}

	return ExperimentStatusColorWarning, fmt.Errorf("invalid experiment status: %q", s.String())
}
