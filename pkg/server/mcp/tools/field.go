package tools

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

// inputErrorField returns the JSON path of the first field in raw that fails
// to decode into T, such as "query.TaskIDs[0]", or "" if unknown. encoding/json
// reports no path for errors from custom unmarshalers like ULIDs.
func inputErrorField[T any](raw []byte) string {
	return failingField(reflect.TypeFor[T](), raw, "")
}

// Walks the input shape to locate a JSON value that cannot decode to its Go
// field.
func failingField(t reflect.Type, raw json.RawMessage, path string) string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	fails := func(t reflect.Type, raw json.RawMessage) bool {
		return json.Unmarshal(raw, reflect.New(t).Interface()) != nil
	}

	switch t.Kind() {
	case reflect.Struct:
		var object map[string]json.RawMessage
		if json.Unmarshal(raw, &object) != nil {
			return path
		}
		for i := range t.NumField() {
			f := t.Field(i)
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if name == "" {
				name = f.Name
			}
			if value, ok := object[name]; ok && f.IsExported() && fails(f.Type, value) {
				if path != "" {
					name = path + "." + name
				}
				return failingField(f.Type, value, name)
			}
		}
	case reflect.Slice:
		var items []json.RawMessage
		if json.Unmarshal(raw, &items) != nil {
			return path
		}
		for i, item := range items {
			if fails(t.Elem(), item) {
				return failingField(t.Elem(), item, fmt.Sprintf("%s[%d]", path, i))
			}
		}
	}
	return path
}
