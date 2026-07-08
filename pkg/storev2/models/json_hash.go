package models

import (
	"encoding/json"
	"slices"
)

// JSONBytesForHash returns JSON bytes normalized for hashing: values round-trip
// through encoding/json so object keys are emitted in sorted order. Invalid
// JSON is returned unchanged (copy). Numbers become float64 when decoded as
// any; empty input returns nil.
//
// TODO: this is implemented by the fields.JSONB type with Normalize() so we should
// use that instead.
func JSONBytesForHash(b []byte) []byte {
	if len(b) == 0 {
		return nil
	}
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		return slices.Clone(b)
	}
	out, err := json.Marshal(v)
	if err != nil {
		return slices.Clone(b)
	}
	return out
}
