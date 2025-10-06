package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// Each AutomatedMetric value is associated to a single computational function
// in the [flask.AutomatedMetricsTask].
type AutomatedMetric uint8

const (
	AutomatedMetricUnknown AutomatedMetric = iota
	AutomatedMetricFKGL                    // Flesch-Kincaid grade level
	AutomatedMetricFRE                     // Flesch reading ease

	// The terminator is used to determine the last value of the enum. It should be
	// the last value in the list and is automatically incremented when enums are
	// added above it.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	AutomatedMetricTerminator
)

// Metric names, associated to metrics by index.
var AutomatedMetricNames = [3]string{
	"unknown",
	"fkgl",
	"fre",
}

func ParseAutomatedMetric(s any) (AutomatedMetric, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return AutomatedMetricUnknown, nil
		}

		for i, name := range AutomatedMetricNames {
			if name == s {
				return AutomatedMetric(i), nil
			}
		}

		return AutomatedMetricUnknown, fmt.Errorf("invalid automated metric: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return AutomatedMetricUnknown, fmt.Errorf("cannot parse %v to AutomatedMetric", v)
		}
		return AutomatedMetric(uint8(v)), nil
	case uint8:
		return AutomatedMetric(v), nil
	case AutomatedMetric:
		return v, nil
	default:
		return AutomatedMetricUnknown, fmt.Errorf("cannot parse %T to AutomatedMetric", s)
	}
}

func (m AutomatedMetric) String() string {
	if m >= AutomatedMetricTerminator {
		return AutomatedMetricNames[0]
	}
	return AutomatedMetricNames[m]
}

func (m AutomatedMetric) Uint8() uint8 {
	return uint8(m)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m AutomatedMetric) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *AutomatedMetric) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *m, err = ParseAutomatedMetric(v); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Database Interaction
//===========================================================================

func (s *AutomatedMetric) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*s, err = ParseAutomatedMetric(x)
		return err
	case []byte:
		*s, err = ParseAutomatedMetric(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into an automated metric", src)
}

func (s AutomatedMetric) Value() (driver.Value, error) {
	return s.String(), nil
}
