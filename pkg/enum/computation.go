package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// Each Computation value is associated to a single computation of a metric
// in the [flask.AutomatedMetricsTask].
type Computation uint8

const (
	// Unknown or not specified
	ComputationUnknown Computation = iota

	// Flesch-Kincaid grade level
	ComputationFKGL
	// Flesch reading ease
	ComputationFRE

	// The terminator is used to determine the last value of the enum. It should be
	// the last value in the list and is automatically incremented when enums are
	// added above it.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	ComputationTerminator
)

// Metric names, associated to metrics by index.
var ComputationNames = [3]string{
	"unknown",
	"fkgl",
	"fre",
}

func ParseComputation(s any) (Computation, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return ComputationUnknown, nil
		}

		for i, name := range ComputationNames {
			if name == s {
				return Computation(i), nil
			}
		}

		return ComputationUnknown, fmt.Errorf("invalid Computation: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return ComputationUnknown, fmt.Errorf("cannot parse %v to Computation", v)
		}
		return Computation(uint8(v)), nil
	case uint8:
		return Computation(v), nil
	case Computation:
		return v, nil
	default:
		return ComputationUnknown, fmt.Errorf("cannot parse %T to Computation", s)
	}
}

func (m Computation) String() string {
	if m >= ComputationTerminator {
		return ComputationNames[0]
	}
	return ComputationNames[m]
}

func (m Computation) Uint8() uint8 {
	return uint8(m)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m Computation) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *Computation) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *m, err = ParseComputation(v); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Database Interaction
//===========================================================================

func (s *Computation) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*s, err = ParseComputation(x)
		return err
	case []byte:
		*s, err = ParseComputation(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into a Computation", src)
}

func (s Computation) Value() (driver.Value, error) {
	return s.String(), nil
}
