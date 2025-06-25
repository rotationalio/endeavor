package enum

import (
	"database/sql/driver"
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
)

var outputTypeStrings = map[string]OutputType{
	"unknown":  OutputTypeUnknown,
	"text":     OutputTypeText,
	"markdown": OutputTypeMarkdown,
	"json":     OutputTypeJSON,
	"xml":      OutputTypeXML,
	"csv":      OutputTypeCSV,
	"html":     OutputTypeHTML,
	"yaml":     OutputTypeYAML,
}

// ParseOutputType parses the given value into an OutputType.
func ParseOutputType(s any) (OutputType, error) {
	switch v := s.(type) {
	case string:
		s = strings.ToLower(v)
		if s == "" {
			return OutputTypeUnknown, nil
		}

		if ot, ok := outputTypeStrings[v]; ok {
			return ot, nil
		}
		return OutputTypeUnknown, fmt.Errorf("invalid output type: %q", s)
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
	switch o {
	case OutputTypeText:
		return "text"
	case OutputTypeMarkdown:
		return "markdown"
	case OutputTypeJSON:
		return "json"
	case OutputTypeXML:
		return "xml"
	case OutputTypeCSV:
		return "csv"
	case OutputTypeHTML:
		return "html"
	case OutputTypeYAML:
		return "yaml"
	default:
		return "unknown"
	}
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (m OutputType) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}

func (m *OutputType) UnmarshalJSON(data []byte) (err error) {
	var s string
	if err = json.Unmarshal(data, &s); err != nil {
		return err
	}

	if *m, err = ParseOutputType(s); err != nil {
		return err
	}
	return nil
}

//============================================================================
// Database Interactions
//============================================================================

func (d *OutputType) Scan(src any) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*d, err = ParseOutputType(x)
		return err
	case []byte:
		*d, err = ParseOutputType(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into OutputType", src)
}

func (d OutputType) Value() (driver.Value, error) {
	return d.String(), nil
}

// TODO: Add function returning icons for each output type
