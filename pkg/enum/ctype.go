package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

// ContentType is the type of content that a comment is associated with, all content
// types specified need to have their own table in the database.
type ContentType uint8

const (
	ContentTypeUnknown ContentType = iota
	ContentTypeGeneration
	ContentTypeExperiment

	// The terminator is used to determine the last value of the enum. It should be
	// the last value in the list and is automatically incremented when enums are
	// added above it.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	ContentTypeTerminator
)

var ContentTypeNames = [3]string{
	"unknown", "generation", "experiment",
}

var ContentTypePlurals = [3]string{
	"unknown", "generations", "experiments",
}

func ParseContentType(s any) (ContentType, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return ContentTypeUnknown, nil
		}

		for i, name := range ContentTypeNames {
			if name == s {
				return ContentType(i), nil
			}
		}

		return ContentTypeUnknown, fmt.Errorf("invalid data type: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return ContentTypeUnknown, fmt.Errorf("cannot parse %v to ContentType", v)
		}
		return ContentType(uint8(v)), nil
	case uint8:
		return ContentType(v), nil
	case ContentType:
		return v, nil
	default:
		return ContentTypeUnknown, fmt.Errorf("cannot parse %T to ContentType", s)
	}
}

func (d ContentType) String() string {
	if d >= ContentTypeTerminator {
		return ContentTypeNames[0]
	}
	return ContentTypeNames[d]
}

func (d ContentType) Pluralize() string {
	if d >= ContentTypeTerminator {
		return ContentTypePlurals[0]
	}
	return ContentTypePlurals[d]
}

func (d ContentType) Uint8() uint8 {
	return uint8(d)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (d ContentType) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

func (d *ContentType) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *d, err = ParseContentType(v); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Database Interaction
//===========================================================================

func (s *ContentType) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*s, err = ParseContentType(x)
		return err
	case []byte:
		*s, err = ParseContentType(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into a data type", src)
}

func (s ContentType) Value() (driver.Value, error) {
	return s.String(), nil
}
