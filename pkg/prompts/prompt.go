package prompts

import (
	"go.rtnl.ai/endeavor/pkg/horizon/render"
)

func Render(template string, format render.Type, context Context) (_ string, err error) {
	return render.Render(format, template, context)
}
