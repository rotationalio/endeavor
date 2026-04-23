package render

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
)

// Find all % signs not preceded by another % sign.
var directives = regexp.MustCompile(`%([^%]|$)`)

// The Format renderer (also referred to as f-string) is a simple string template
// formatter that uses C-style string formatting directives to render the template.
//
// Currently: this renderer converts the context data into an array of strings ordered
// by the keys of the context data. This array is then passed to the sprintf template.
//
// TODO: Implement python format style rendering with the use of key names.
// See: https://github.com/slongfield/pyfmt
type Format struct{}

func (f *Format) Validate(template string, data map[string]any) error {
	matches := len(directives.FindAllString(template, -1))
	if matches != len(data) {
		return fmt.Errorf("template contains %d directives but received %d values", len(data), matches)
	}
	return nil
}

func (f *Format) Render(template string, data map[string]any) (string, error) {
	keys := slices.Sorted(maps.Keys(data))
	values := make([]any, 0, len(data))
	for _, key := range keys {
		values = append(values, data[key])
	}
	return fmt.Sprintf(template, values...), nil
}
