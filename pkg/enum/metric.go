package enum

import (
	"database/sql/driver"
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
	MetricTypeNumeric
	MetricTypeFreeText
)

var MetricTypeStrings = map[string]MetricType{
	"unknown":        MetricTypeUnknown,
	"boolean":        MetricTypeBoolean,
	"3-point-likert": MetricTypeThreePointLikert,
	"5-point-likert": MetricTypeFivePointLikert,
	"numeric":        MetricTypeNumeric,
	"free-text":      MetricTypeFreeText,
}

func ParseMetricType(s any) (MetricType, error) {
	switch v := s.(type) {
	case string:
		s = strings.ToLower(v)
		if s == "" {
			return MetricTypeUnknown, nil
		}

		if mt, ok := MetricTypeStrings[v]; ok {
			return mt, nil
		}
		return MetricTypeUnknown, fmt.Errorf("invalid metric type: %q", s)
	case uint8:
		return MetricType(v), nil
	case MetricType:
		return v, nil
	default:
		return MetricTypeUnknown, fmt.Errorf("cannot parse %T to MetricType", s)
	}
}

func (m MetricType) String() string {
	switch m {
	case MetricTypeBoolean:
		return "boolean"
	case MetricTypeThreePointLikert:
		return "3-point-likert"
	case MetricTypeFivePointLikert:
		return "5-point-likert"
	case MetricTypeNumeric:
		return "numeric"
	case MetricTypeFreeText:
		return "free-text"
	default:
		return "unknown"
	}
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m MetricType) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *MetricType) UnmarshalJSON(data []byte) (err error) {
	var s string
	if err = json.Unmarshal(data, &s); err != nil {
		return err
	}

	if *m, err = ParseMetricType(s); err != nil {
		return err
	}
	return nil
}

//============================================================================
// Database Interactions
//============================================================================

func (d *MetricType) Scan(src any) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*d, err = ParseMetricType(x)
		return err
	case []byte:
		*d, err = ParseMetricType(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into MetricType", src)
}

func (d MetricType) Value() (driver.Value, error) {
	return d.String(), nil
}

//============================================================================
// Icon Mapping
//============================================================================

type MetricIcon string

const (
	MetricIconUnknown          MetricIcon = "far fa-fw fa-question-circle"
	MetricIconBoolean          MetricIcon = "far fa-fw fa-thumbs-up"
	MetricIconThreePointLikert MetricIcon = "fas fa-fw fa-balance-scale"
	MetricIconFivePointLikert  MetricIcon = "fas fa-fw fa-sliders-h"
	MetricIconNumeric          MetricIcon = "fas fa-fw fa-hashtag"
	MetricIconFreeText         MetricIcon = "fas fa-fw fa-file-alt"
)

var metricIconStrings = map[MetricType]MetricIcon{
	MetricTypeUnknown:          MetricIconUnknown,
	MetricTypeBoolean:          MetricIconBoolean,
	MetricTypeThreePointLikert: MetricIconThreePointLikert,
	MetricTypeFivePointLikert:  MetricIconFivePointLikert,
	MetricTypeNumeric:          MetricIconNumeric,
	MetricTypeFreeText:         MetricIconFreeText,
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
