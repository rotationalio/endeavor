package api

import "encoding/json"

// This file provides special struct types to be able to distinguish between zero and
// empty values in order to conform with the specifications of the OpenRouter API.

// IntValue represents an integer value that is valid or invalid.
type IntValue struct {
	value int
	valid bool
}

func (i IntValue) Value() (int, bool) {
	if !i.valid {
		return 0, false
	}
	return i.value, true
}

func (i IntValue) IsZero() bool {
	return !i.valid
}

func (i IntValue) MarshalJSON() ([]byte, error) {
	return json.Marshal(i.value)
}

func NewIntValue(value int) IntValue {
	return IntValue{
		value: value,
		valid: true,
	}
}

// FloatValue represents a float value that is valid or invalid.
type FloatValue struct {
	value float64
	valid bool
}

func (f FloatValue) Value() (float64, bool) {
	if !f.valid {
		return 0, false
	}
	return f.value, true
}

func (f FloatValue) IsZero() bool {
	return !f.valid
}

func (f FloatValue) MarshalJSON() ([]byte, error) {
	return json.Marshal(f.value)
}

func NewFloatValue(value float64) FloatValue {
	return FloatValue{
		value: value,
		valid: true,
	}
}
