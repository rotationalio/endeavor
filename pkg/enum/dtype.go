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
)

var DataTypeStrings = map[string]DataType{
	"unknown":  DataTypeUnknown,
	"boolean":  DataTypeBoolean,
	"uint":     DataTypeUInt,
	"int":      DataTypeInt,
	"float":    DataTypeFloat,
	"string":   DataTypeString,
	"date":     DataTypeDate,
	"document": DataTypeDocument,
}

func ParseDataType(s any) (DataType, error) {
	switch v := s.(type) {
	case string:
		s = strings.ToLower(v)
		if s == "" {
			return DataTypeUnknown, nil
		}

		if dt, ok := DataTypeStrings[v]; ok {
			return dt, nil
		}
		return DataTypeUnknown, fmt.Errorf("invalid data type: %q", s)
	case uint8:
		return DataType(v), nil
	case DataType:
		return v, nil
	default:
		return DataTypeUnknown, fmt.Errorf("cannot parse %T to DataType", s)
	}
}

func (d DataType) String() string {
	switch d {
	case DataTypeBoolean:
		return "boolean"
	case DataTypeUInt:
		return "uint"
	case DataTypeInt:
		return "int"
	case DataTypeFloat:
		return "float"
	case DataTypeString:
		return "string"
	case DataTypeDate:
		return "date"
	case DataTypeDocument:
		return "document"
	default:
		return "unknown"
	}
}

//============================================================================
// JSON Serialization and Deserialization
//============================================================================

func (d DataType) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.String())
}

func (d *DataType) UnmarshalJSON(data []byte) (err error) {
	var s string
	if err = json.Unmarshal(data, &s); err != nil {
		return err
	}

	if *d, err = ParseDataType(s); err != nil {
		return err
	}
	return nil
}

//============================================================================
// Database Interactions
//============================================================================

func (d *DataType) Scan(src any) (err error) {
	switch x := src.(type) {
	case nil:
		return nil
	case string:
		*d, err = ParseDataType(x)
		return err
	case []byte:
		*d, err = ParseDataType(string(x))
		return err
	}

	return fmt.Errorf("cannot scan %T into DataType", src)
}

func (d DataType) Value() (driver.Value, error) {
	return d.String(), nil
}
