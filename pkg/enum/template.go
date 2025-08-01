package enum

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Supported template formats for rendering prompts.
type TemplateFormat uint8

const (
	TemplateFormatUnknown TemplateFormat = iota
	TemplateFormatFString
	TemplateFormatJinja
	TemplateFormatGo
)

var templateFormatStrings = map[string]TemplateFormat{
	"unknown":  TemplateFormatUnknown,
	"f-string": TemplateFormatFString,
	"jinja":    TemplateFormatJinja,
	"go":       TemplateFormatGo,
}

func ParseTemplateFormat(s any) (TemplateFormat, error) {
	switch v := s.(type) {
	case string:
		s = strings.ToLower(v)
		if s == "" {
			return TemplateFormatUnknown, nil
		}

		if tf, ok := templateFormatStrings[v]; ok {
			return tf, nil
		}
		return TemplateFormatUnknown, fmt.Errorf("invalid template format: %q", s)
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
	switch f {
	case TemplateFormatFString:
		return "f-string"
	case TemplateFormatJinja:
		return "jinja"
	case TemplateFormatGo:
		return "go"
	default:
		return "unknown"
	}
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m TemplateFormat) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *TemplateFormat) UnmarshalJSON(data []byte) (err error) {
	var s string
	if err = json.Unmarshal(data, &s); err != nil {
		return err
	}

	if *m, err = ParseTemplateFormat(s); err != nil {
		return err
	}
	return nil
}
