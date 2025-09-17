package prompts

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/templates"
)

func Render(template string, format enum.TemplateFormat, context Context) (_ string, err error) {
	var tmpl templates.Formatter
	if tmpl, err = templates.New(format); err != nil {
		return "", err
	}

	return tmpl.Render(template, context)
}
