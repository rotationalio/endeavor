package render

import (
	"bytes"
	text "text/template"
)

type Template struct {
	template *text.Template
}

func NewTemplate(template string) (_ *Template, err error) {
	t := &Template{}
	if t.template, err = text.New("").Parse(template); err != nil {
		return nil, err
	}
	return t, nil
}

func (t *Template) Render(data map[string]any) (_ string, err error) {
	var buf bytes.Buffer
	if err = t.template.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
