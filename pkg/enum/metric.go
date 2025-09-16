package enum

import (
	"encoding/json"
	"fmt"
	"strings"
)

type MetricType uint8

const (
	MetricTypeUnknown MetricType = iota
	MetricTypeBoolean
	MetricTypeThreePointLikert
	MetricTypeFivePointLikert
	MetricTypeCategorical
	MetricTypeNumeric
	MetricTypeComputed
	MetricTypeRanking

	// The terminator is used to determine the last value of the enum. It should be
	// the last value in the list and is automatically incremented when enums are
	// added above it.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	metricTypeTerminator
)

var metricTypeNames = [8]string{
	"unknown", "boolean", "3-point-likert", "5-point-likert",
	"categorical", "numeric", "computed", "ranking",
}

func ParseMetricType(s any) (MetricType, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return MetricTypeUnknown, nil
		}

		for i, name := range metricTypeNames {
			if name == s {
				return MetricType(i), nil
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

func (m MetricType) String() string {
	if m >= metricTypeTerminator {
		return metricTypeNames[0]
	}
	return metricTypeNames[m]
}

func (m MetricType) Value() uint8 {
	return uint8(m)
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

//============================================================================
// Icon Mapping
//============================================================================

type MetricIcon string

const (
	MetricIconUnknown          MetricIcon = "far fa-fw fa-question-circle"
	MetricIconBoolean          MetricIcon = "far fa-fw fa-lightbulb"
	MetricIconThreePointLikert MetricIcon = "fas fa-fw fa-balance-scale"
	MetricIconFivePointLikert  MetricIcon = "fas fa-fw fa-star-half-alt"
	MetricIconCategorical      MetricIcon = "fas fa-fw fa-tags"
	MetricIconNumeric          MetricIcon = "fas fa-fw fa-hashtag"
	MetricIconComputed         MetricIcon = "fas fa-fw fa-calculator"
	MetricIconRanking          MetricIcon = "fas fa-fw fa-list-ol"
)

var metricIconStrings = map[MetricType]MetricIcon{
	MetricTypeUnknown:          MetricIconUnknown,
	MetricTypeBoolean:          MetricIconBoolean,
	MetricTypeThreePointLikert: MetricIconThreePointLikert,
	MetricTypeFivePointLikert:  MetricIconFivePointLikert,
	MetricTypeCategorical:      MetricIconCategorical,
	MetricTypeNumeric:          MetricIconNumeric,
	MetricTypeComputed:         MetricIconComputed,
	MetricTypeRanking:          MetricIconRanking,
}

func Icon(t string) (MetricIcon, error) {
	mt, err := ParseMetricType(t)
	if err != nil {
		return MetricIconUnknown, err
	}

	if icon, ok := metricIconStrings[mt]; ok {
		return icon, nil
	}
	return metricIconStrings[MetricTypeUnknown], nil
}
