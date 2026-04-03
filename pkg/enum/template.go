package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// Supported template formats for rendering prompts.
type TemplateFormat uint8

const (
	TemplateFormatUnknown TemplateFormat = iota
	TemplateFormatSprintf
	TemplateFormatJinja
	TemplateFormatGo

	// The terminator is used to determine the last value of the enum. It should be
	// the last value in the list and is automatically incremented when enums are
	// added above it.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	templateFormatTerminator
)

var templateFormatNames = []string{"unknown", "sprintf", "jinja", "go"}

func ParseTemplateFormat(s any) (TemplateFormat, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return TemplateFormatUnknown, nil
		}

		for i, name := range templateFormatNames {
			if name == s {
				return TemplateFormat(i), nil
			}
		}

		return TemplateFormatUnknown, fmt.Errorf("invalid template format: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return TemplateFormatUnknown, fmt.Errorf("cannot parse %v to TemplateFormat", v)
		}
		return TemplateFormat(uint8(v)), nil
	case uint8:
		return TemplateFormat(v), nil
	case TemplateFormat:
		return v, nil
	default:
		return TemplateFormatUnknown, fmt.Errorf("cannot parse %T to TemplateFormat", s)
	}
}

// String returns the string representation of the TemplateFormat.
func (f TemplateFormat) String() string {
	if f >= templateFormatTerminator {
		return templateFormatNames[0]
	}
	return templateFormatNames[f]
}

func (f TemplateFormat) Uint8() uint8 {
	return uint8(f)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m TemplateFormat) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *TemplateFormat) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *m, err = ParseTemplateFormat(v); err != nil {
		return err
	}
	return nil
}

func (m TemplateFormat) MarshalYAML() (any, error) {
	return m.String(), nil
}

func (m *TemplateFormat) UnmarshalYAML(unmarshal func(any) error) (err error) {
	var s string
	if err = unmarshal(&s); err != nil {
		return err
	}

	if *m, err = ParseTemplateFormat(s); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Database Interaction
//===========================================================================

func (s *TemplateFormat) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*s, err = ParseTemplateFormat(x)
		return err
	case []byte:
		*s, err = ParseTemplateFormat(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into a template format", src)
}

func (s TemplateFormat) Value() (driver.Value, error) {
	return s.String(), nil
}
