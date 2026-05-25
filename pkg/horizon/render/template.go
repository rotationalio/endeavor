package render

import (
	"bytes"
	text "text/template"
)

// Go template engine [Renderer].
type Template struct {
	template *text.Template
}

// Ensure [Template] implements the [Renderer] interface.
var _ Renderer = &Template{}

// Creates a new [Template] from a template string.
func NewTemplate(template string) (_ *Template, err error) {
	t := &Template{}
	if t.template, err = text.New("").Parse(template); err != nil {
		return nil, err
	}
	return t, nil
}

// Renders a template with the given data using the [text.Template] renderer.
func (t *Template) Render(data map[string]any) (_ string, err error) {
	var buf bytes.Buffer
	if err = t.template.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
