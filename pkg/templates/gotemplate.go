package templates

import (
	"bytes"
	"text/template"
)

// GoTemplate implements a template formatter for Go's text/template package.
type GoTemplate struct{}

func NewGoTemplate() *GoTemplate {
	return &GoTemplate{}
}

func (g *GoTemplate) Validate(tmpl string) (err error) {
	_, err = template.New("").Parse(tmpl)
	return err
}

func (g *GoTemplate) Render(tmpl string, data map[string]any) (s string, err error) {
	var t *template.Template
	if t, err = template.New("").Parse(tmpl); err != nil {
		return "", err
	}

	var buf []byte
	os := bytes.NewBuffer(buf)
	if err = t.Execute(os, data); err != nil {
		return "", err
	}

	return os.String(), nil
}
