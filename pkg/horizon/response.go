package horizon

import (
	"reflect"
	"time"
)

// Standardizes the allowed response type for all LLM clients and providers.
type Response struct {
	ID          string
	Output      []Output
	Attachments []*Attachment
	Created     time.Time
	Model       string
	Usage       Usage
	Meta        Meta
}

// Represents the LLM output that is returned to the user.
type Output struct {
	ID        string
	Role      Role
	Status    string
	Type      OutputType
	Content   string
	Citations []Citation
	Meta      Meta
}

type Citation struct {
	StartIndex  int64
	EndIndex    int64
	Title       string
	URL         string
	Description string
}

type Meta map[string]any

// Puts a string value into the meta data if it is a string  and it is not empty.
func (m Meta) PutString(key string, value any) {
	if s, ok := underlyingString(value); ok && s != "" {
		m[key] = s
	}
}

func underlyingString(value any) (string, bool) {
	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.String {
		return rv.String(), true
	}

	if rv.Kind() == reflect.Ptr && !rv.IsNil() {
		return underlyingString(rv.Elem().Interface())
	}

	return "", false
}
