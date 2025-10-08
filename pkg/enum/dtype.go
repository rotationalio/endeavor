package enum

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
)

type DataType uint8

const (
	DataTypeUnknown DataType = iota
	DataTypeBoolean
	DataTypeUInt
	DataTypeInt
	DataTypeFloat
	DataTypeString
	DataTypeDate
	DataTypeDocument

	// The terminator is used to determine the last value of the enum. It should be
	// the last value in the list and is automatically incremented when enums are
	// added above it.
	// NOTE: you should not reorder the enums, just append them to the list above
	// to add new values.
	dataTypeTerminator
)

var dataTypeNames = [8]string{
	"unknown", "boolean", "uint", "int", "float", "string", "date", "document",
}

func ParseDataType(s any) (DataType, error) {
	switch v := s.(type) {
	case string:
		s = strings.TrimSpace(strings.ToLower(v))
		if s == "" {
			return DataTypeUnknown, nil
		}

		for i, name := range dataTypeNames {
			if name == s {
				return DataType(i), nil
			}
		}

		return DataTypeUnknown, fmt.Errorf("invalid data type: %q", s)
	case float64:
		if v < 0 || v > float64(^uint8(0)) || v != float64(uint8(v)) {
			return DataTypeUnknown, fmt.Errorf("cannot parse %v to DataType", v)
		}
		return DataType(uint8(v)), nil
	case uint8:
		return DataType(v), nil
	case DataType:
		return v, nil
	default:
		return DataTypeUnknown, fmt.Errorf("cannot parse %T to DataType", s)
	}
}

func (d DataType) String() string {
	if d >= dataTypeTerminator {
		return dataTypeNames[0]
	}
	return dataTypeNames[d]
}

func (d DataType) Uint8() uint8 {
	return uint8(d)
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (d DataType) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

func (d *DataType) UnmarshalJSON(data []byte) (err error) {
	var v any
	if err = json.Unmarshal(data, &v); err != nil {
		return err
	}

	if *d, err = ParseDataType(v); err != nil {
		return err
	}
	return nil
}

//===========================================================================
// Database Interaction
//===========================================================================

func (s *DataType) Scan(src interface{}) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*s, err = ParseDataType(x)
		return err
	case []byte:
		*s, err = ParseDataType(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into a data type", src)
}

func (s DataType) Value() (driver.Value, error) {
	return s.String(), nil
}
