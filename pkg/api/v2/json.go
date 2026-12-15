package api

import (
	"bytes"
	"encoding/json"

	"go.rtnl.ai/ulid"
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

// PatchULID represents an optional ULID field in a PATCH request, distinguishing
// between omitted (Set == false), explicitly cleared (Set == true, !Value.Valid),
// and set to a ULID (Set == true, Value.Valid).
type PatchULID struct {
	Set   bool
	Value ulid.NullULID
}

func (p *PatchULID) UnmarshalJSON(data []byte) error {
	p.Set = true

	trimmed := bytes.TrimSpace(data)
	if bytes.Equal(trimmed, jsonNull) || bytes.Equal(trimmed, []byte(`""`)) {
		p.Value = ulid.NullULID{}
		return nil
	}

	var id ulid.NullULID
	if err := json.Unmarshal(trimmed, &id); err != nil {
		return err
	}

	if !id.Valid || id.ULID.IsZero() {
		p.Value = ulid.NullULID{}
	} else {
		p.Value = id
	}
	return nil
}

func (p PatchULID) MarshalJSON() ([]byte, error) {
	if !p.Set || !p.Value.Valid || p.Value.ULID.IsZero() {
		return jsonNull, nil
	}
	return json.Marshal(p.Value)
}
