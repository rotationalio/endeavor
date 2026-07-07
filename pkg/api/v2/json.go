package api

import (
	"bytes"
	"encoding/json"
)

type NestedJSON json.RawMessage

var (
	jsonNull        = []byte("null")
	jsonEmptyObject = []byte("{}")
	jsonEmptyArray  = []byte("[]")
	jsonEmptyString = []byte("")
)

// Returns true if the NestedJSON is empty or nil or if it is json null or an empty
// object, empty string, or empty array.
func (n NestedJSON) IsZero() bool {
	if len(n) == 0 {
		return true
	}

	return bytes.Equal(n, jsonNull) || bytes.Equal(n, jsonEmptyObject) || bytes.Equal(n, jsonEmptyArray) || bytes.Equal(n, jsonEmptyString)
}

func (n *NestedJSON) UnmarshalJSON(data []byte) error {
	*n = append((*n)[0:0], data...)
	return nil
}
func (n NestedJSON) MarshalJSON() ([]byte, error) {
	if len(n) == 0 {
		return []byte("null"), nil
	}
	return n, nil
}
