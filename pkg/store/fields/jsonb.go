package fields

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"slices"
)

type JSONB []byte

type NullJSONB struct {
	JSONB JSONB
	Valid bool
}

var JSONNull = []byte("null")

//============================================================================
// Hashing Helpers
//============================================================================

// Normalizes the JSON bytes for hashing: values round-trip through encoding/json so
// object keys are emitted in sorted order. Invalid JSON is returned unchanged (copy).
// Numbers become float64 when decoded as any; empty input returns nil.
func (j JSONB) Normalize() []byte {
	if len(j) == 0 {
		return nil
	}

	var v any
	if err := json.Unmarshal(j, &v); err != nil {
		return slices.Clone(j)
	}

	// If we successfully unmarshaled the JSON, we should be able to marshal it back
	// without an error. This guard is here for types that implement json.Marshaler
	// and return a non-json error when marshaling.
	out, err := json.Marshal(v)
	if err != nil {
		return slices.Clone(j)
	}

	return out
}

//============================================================================
// JSONB Methods
//============================================================================

func (j *JSONB) Scan(src any) error {
	if src == nil {
		*j = nil
		return nil
	}

	switch src := src.(type) {
	case []byte:
		*j = append((*j)[0:0], src...)
	case string:
		*j = append((*j)[0:0], src...)
	default:
		return fmt.Errorf("cannot scan %T into JSONB", src)
	}

	// If the JSONB value is NULL, then set the value to nil.
	if bytes.Equal([]byte(*j), JSONNull) {
		*j = nil
	}
	return nil
}

func (j JSONB) Value() (driver.Value, error) {
	if len(j) == 0 {
		return nil, nil
	}
	return []byte(j), nil
}

func (j JSONB) IsNil() bool {
	return len(j) == 0
}

func (j JSONB) IsNull() bool {
	return len(j) == 0 || bytes.Equal(j, JSONNull)
}

func (j JSONB) UnmarshalTo(dst any) error {
	if len(j) == 0 {
		return nil
	}
	return json.Unmarshal(j, dst)
}

func (j *JSONB) MarshalFrom(src any) (err error) {
	if src == nil {
		*j = nil
		return nil
	}

	var data []byte
	if data, err = json.Marshal(src); err != nil {
		return err
	}

	*j = append((*j)[0:0], data...)
	return nil
}

//============================================================================
// NullJSONB Methods
//============================================================================

func (j *NullJSONB) Scan(src any) (err error) {
	if src == nil {
		j.JSONB, j.Valid = nil, false
		return nil
	}

	if err = j.JSONB.Scan(src); err != nil {
		j.Valid = false
		return err
	}

	j.Valid = true
	return nil
}

func (j NullJSONB) Value() (driver.Value, error) {
	if !j.Valid {
		return nil, nil
	}
	return j.JSONB.Value()
}

func (j NullJSONB) UnmarshalTo(dst any) error {
	if !j.Valid {
		return nil
	}
	return j.JSONB.UnmarshalTo(dst)
}

func (j *NullJSONB) MarshalFrom(src any) (err error) {
	if err = j.JSONB.MarshalFrom(src); err != nil {
		j.Valid = false
		return err
	}

	if bytes.Equal(j.JSONB, JSONNull) {
		j.Valid = false
		j.JSONB = nil
		return nil
	}

	j.Valid = true
	return nil
}
