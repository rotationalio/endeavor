package prompts

import "encoding/json"

const DefaultKey = "context"

// Context represents a generic JSON context that can be easily manipulated and
// rendered into templates.
type Context map[string]any

// Parse the context from a string or JSON string.
func ParseContext(s string) (context Context) {
	context = Context{}

	// Try to parse as a JSON string
	if err := json.Unmarshal([]byte(s), &context); err == nil {
		return context
	}

	// Otherwise, treat the string as a single value
	return Context{DefaultKey: s}
}

// Render the context as a human-readable string.
func (c Context) String() (_ string, err error) {
	var data []byte

	// Marshal as pretty-printed JSON
	if data, err = json.MarshalIndent(c, "", "  "); err != nil {
		return "", err
	}

	return string(data), nil
}
