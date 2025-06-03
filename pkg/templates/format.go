package templates

import (
	"errors"

	"github.com/rotationalio/endeavor/pkg/enum"
)

// Formatter is an interface that defines methods for validating and rendering string
// templates.
type Formatter interface {
	Validate(template string) error
	Render(template string, data map[string]any) (string, error)
}

func New(format enum.TemplateFormat) (Formatter, error) {
	switch format {
	case enum.TemplateFormatFString:
		return NewFString(), nil
	case enum.TemplateFormatJinja:
		return NewJinja(), nil
	case enum.TemplateFormatGo:
		return NewGoTemplate(), nil
	default:
		return nil, errors.New("unsupported template format: " + format.String())
	}
}

// Ensure that all formatters implement the Formatter interface.
var _ Formatter = (*FString)(nil)
var _ Formatter = (*Jinja)(nil)
var _ Formatter = (*GoTemplate)(nil)
