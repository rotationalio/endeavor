package templates

// Formatter is an interface that defines methods for validating and rendering string
// templates.
type Formatter interface {
	Validate(template string) error
	Render(template string, data map[string]any) (string, error)
}

// Ensure that all formatters implement the Formatter interface.
var _ Formatter = (*FString)(nil)
var _ Formatter = (*Jinja)(nil)
var _ Formatter = (*GoTemplate)(nil)
