package render

import (
	"bytes"
	text "text/template"
)

type Template struct {
	template *text.Template
}

func (t *Template) Validate(template string, data map[string]any) (err error) {
	if t.template, err = text.New("").Parse(template); err != nil {
		return err
	}
	return nil
}

func (t *Template) Render(template string, data map[string]any) (_ string, err error) {
	if t.template == nil {
		if t.template, err = text.New("").Parse(template); err != nil {
			return "", err
		}
	}

	var buf bytes.Buffer
	if err = t.template.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}
