package enum

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Supported output types for evaluating prompts.
type OutputType uint8

const (
	OutputTypeUnknown OutputType = iota
	OutputTypeText
	OutputTypeMarkdown
	OutputTypeJSON
	OutputTypeXML
	OutputTypeCSV
	OutputTypeHTML
	OutputTypeYAML

	// The terminator is used to determine the last value of the enum. It should be
	// the last value in the list and is automatically incremented when enums are
	// added above it.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	outputTypeTerminator
)

var outputTypeNames = [8]string{
	"unknown", "text", "markdown", "json", "xml", "csv", "html", "yaml",
}

// ParseOutputType parses the given value into an OutputType.
func ParseOutputType(s any) (OutputType, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return OutputTypeUnknown, nil
		}

		for i, name := range outputTypeNames {
			if name == s {
				return OutputType(i), nil
			}
		}

		return OutputTypeUnknown, fmt.Errorf("invalid output type: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return OutputTypeUnknown, fmt.Errorf("cannot parse %v to OutputType", v)
		}
		return OutputType(uint8(v)), nil
	case uint8:
		return OutputType(v), nil
	case OutputType:
		return v, nil
	default:
		return OutputTypeUnknown, fmt.Errorf("cannot parse %T to OutputType", s)
	}
}

// String returns the string representation of the OutputType.
func (o OutputType) String() string {
	if o >= outputTypeTerminator {
		return outputTypeNames[0]
	}
	return outputTypeNames[o]
}

func (o OutputType) Value() uint8 {
	return uint8(o)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m OutputType) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *OutputType) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *m, err = ParseOutputType(v); err != nil {
		return err
	}
	return nil
}
