package api

import (
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/render"
)

type PromptRenderRequest struct {
	Prompts horizon.Prompts `json:"prompts"`
}

type RenderedPrompt struct {
	Messages []horizon.Message `json:"messages"`
}

func (r *PromptRenderRequest) Validate() (err error) {
	for i, prompt := range r.Prompts {
		if prompt.Role == horizon.RoleUnknown {
			err = errors.ValidationError(err, errors.MissingField("role").SubfieldArray("prompts", i))
		}

		if prompt.Template == "" {
			err = errors.ValidationError(err, errors.MissingField("template").SubfieldArray("prompts", i))
		}

		if prompt.Renderer == render.Unknown {
			err = errors.ValidationError(err, errors.MissingField("renderer").SubfieldArray("prompts", i))
		}
	}
	return err
}
