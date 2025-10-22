package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

type MetricType uint8

// User defined metrics
const (
	MetricTypeUnknown MetricType = iota
	MetricTypeBoolean
	MetricTypeThreePointLikert
	MetricTypeFivePointLikert
	MetricTypeCategorical
	MetricTypeNumeric
	MetricTypeRanking

	// Terminator for user defined metrics
	metricTypeUserTerminator
)

// Computed metrics
const (
	MetricTypeComputed MetricType = iota + 64
	MetricTypeGradeLevel
	MetricTypeReadingEase
	MetricTypeWordTokenCount
	MetricPromptResponseCoherence

	// The terminator is used to determine the last value of the enum. It should be
	// the last value in the list and is automatically incremented when enums are
	// added above it.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	metricTypeComputedTerminator
)

// Metric names and icons for front end display, associated to metrics by index.
var userMetricNames = [7][2]string{
	{"unknown", "far fa-fw fa-question-circle"},
	{"boolean", "far fa-fw fa-lightbulb"},
	{"3-point-likert", "fas fa-fw fa-balance-scale"},
	{"5-point-likert", "fas fa-fw fa-star-half-alt"},
	{"categorical", "fas fa-fw fa-tags"},
	{"numeric", "fas fa-fw fa-hashtag"},
	{"ranking", "fas fa-fw fa-list-ol"},
}

var computedMetricNames = [5][2]string{
	{"computed", "fas fa-fw fa-calculator"},
	{"grade-level", "fas fa-fw fa-graduation-cap"},
	{"reading-ease", "fas fa-fw fa-book-open"},
	{"token-count", "fas fa-fw fa-hashtag"},
	{"pr-coherence", "fas fa-fw fa-puzzle-piece"},
}

func ParseMetricType(s any) (MetricType, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return MetricTypeUnknown, nil
		}

		for i, name := range userMetricNames {
			if name[0] == s {
				return MetricType(i), nil
			}
		}

		for i, name := range computedMetricNames {
			if name[0] == s {
				return MetricType(i + 64), nil
			}
		}

		return MetricTypeUnknown, fmt.Errorf("invalid metric type: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return MetricTypeUnknown, fmt.Errorf("cannot parse %v to MetricType", v)
		}
		return MetricType(uint8(v)), nil
	case uint8:
		return MetricType(v), nil
	case MetricType:
		return v, nil
	default:
		return MetricTypeUnknown, fmt.Errorf("cannot parse %T to MetricType", s)
	}
}

func (m MetricType) names() [2]string {
	switch {
	case m < metricTypeUserTerminator:
		return userMetricNames[m]
	case m >= MetricTypeComputed && m < metricTypeComputedTerminator:
		return computedMetricNames[m-MetricTypeComputed]
	default:
		return userMetricNames[0]
	}
}

func (m MetricType) String() string {
	return m.names()[0]
}

func (m MetricType) Icon() string {
	return m.names()[1]
}

func (m MetricType) Uint8() uint8 {
	return uint8(m)
}

func (m MetricType) IsComputed() bool {
	return m >= MetricTypeComputed && m < metricTypeComputedTerminator
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m MetricType) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *MetricType) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *m, err = ParseMetricType(v); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Database Interaction
//===========================================================================

func (s *MetricType) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*s, err = ParseMetricType(x)
		return err
	case []byte:
		*s, err = ParseMetricType(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into a metric type", src)
}

func (s MetricType) Value() (driver.Value, error) {
	return s.String(), nil
}
