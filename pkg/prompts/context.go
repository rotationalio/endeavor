package prompts

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
)

const DefaultKey = "context"

// Context represents a generic JSON context that can be easily manipulated and
// rendered into templates. This ensures that the context is always a key-value map
// that can be rendered into prompts.
type Context map[string]any

// Create a new context from unparsed JSON data.
func JSONContext(m json.RawMessage) (context Context, err error) {
	var data any
	if err = json.Unmarshal(m, &data); err != nil {
		return nil, err
	}

	switch v := data.(type) {
	case map[string]any:
		return Context(v), nil
	case string:
		if err = json.Unmarshal([]byte(v), &context); err != nil {
			return nil, err
		}
	default:
		return nil, errors.New("context must be a JSON object")
	}

	return context, nil
}

// Create a new context from a plain text string.
func StringContext(s string) Context {
	return Context{DefaultKey: s}
}

// Render the context as a human-readable JSON string.
func (c Context) JSONString() (_ string, err error) {
	var data []byte

	// Marshal as pretty-printed JSON
	if data, err = json.MarshalIndent(c, "", "  "); err != nil {
		return "", err
	}

	return string(data), nil
}

// Render the context as a plain text string.
func (c Context) TextString() (s string) {
	var ok bool
	if s, ok = c[DefaultKey].(string); !ok {
		return ""
	}

	return s
}

func (c *Context) Scan(src interface{}) (err error) {
	switch v := src.(type) {
	case nil:
		return nil
	case string:
		return json.Unmarshal([]byte(v), &c)
	case []byte:
		return json.Unmarshal(v, &c)
	}

	return fmt.Errorf("cannot scan %T into context", src)
}

func (c Context) Value() (driver.Value, error) {
	return json.Marshal(c)
}
