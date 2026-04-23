package render

import (
	"fmt"
)

// Renderer is the primary interface for converting prompt templates into a fully
// rendered input for the LLM. They are only responsible for producing text context.
type Renderer interface {
	Render(template string, data map[string]any) (string, error)
}

// If a renderer implements the Validator interface, it will be used to validate the
// template and data before rendering. Any errors will prevent rendering from occurring.
type Validator interface {
	Validate(template string, data map[string]any) error
}

// RenderFunc is a function that implements the Renderer interface.
type RenderFunc func(template string, data map[string]any) (string, error)

func (f RenderFunc) Render(template string, data map[string]any) (string, error) {
	return f(template, data)
}

var _ Renderer = RenderFunc(nil)

// ValidateFunc is a function that implements the Validator interface.
type ValidateFunc func(template string, data map[string]any) error

func (f ValidateFunc) Validate(template string, data map[string]any) error {
	return f(template, data)
}

var _ Validator = ValidateFunc(nil)

// an enum of the template format type, the string representation of the template format
// type, or a Renderer interface that will be used to render the template and data,
// validating the template and data if it also implements the Validator interface.
func Render(renderer any, template string, data map[string]any) (_ string, err error) {
	var rendering Renderer
	switch val := renderer.(type) {
	case Renderer:
		rendering = val
	case Type:
		switch val {
		case Sprintf:
			rendering = &Format{}
		case Jinja:
			return "", fmt.Errorf("jinja templates are not currently supported")
		case Go:
			rendering = &Template{}
		default:
			return "", fmt.Errorf("unsupported template format: %s", val)
		}
	case string:
		// Parse the template format type from the string.
		var kind Type
		if kind, err = ParseType(val); err != nil {
			return "", err
		}
		return Render(kind, template, data)
	default:
		return "", fmt.Errorf("unsupported renderer type: %T", renderer)
	}

	// Validate the the template and data using the validator if it implements the
	// Validator interface, otherwise ignore the validation step.
	if validator, ok := rendering.(Validator); ok {
		if err := validator.Validate(template, data); err != nil {
			return "", err
		}
	}

	// Render the template using the renderer.
	return rendering.Render(template, data)
}

// Make a new renderer that combines the provided renderer with the provided validators.
func Make(renderer Renderer, validators ...Validator) Renderer {
	return &generic{
		renderer:   renderer,
		validators: validators,
	}
}

// A generic renderer that combines a renderer and a list of validators.
type generic struct {
	renderer   Renderer
	validators []Validator
}

var _ Renderer = (*generic)(nil)
var _ Validator = (*generic)(nil)

// Implements the Renderer interface (but does not call validators).
func (r *generic) Render(template string, data map[string]any) (string, error) {
	if r.renderer == nil {
		// Subsume the nil pointer panic with a more readable error.
		panic("cannot render with a nil renderer")
	}
	return r.renderer.Render(template, data)
}

// Implements the Validator interface.
func (r *generic) Validate(template string, data map[string]any) error {
	for _, validator := range r.validators {
		if err := validator.Validate(template, data); err != nil {
			return err
		}
	}
	return nil
}
