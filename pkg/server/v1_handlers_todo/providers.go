//go:build legacy_v1

// FIXME: (v2-store) retained v1 provider handlers for future v2 parity.

package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

func (s *Server) ProviderLLM(c *gin.Context) {
	var (
		err  error
		in   *api.LLMSearchQuery
		info *ai.Model
		out  *api.LLM
	)
	ctx, _, spanEnd := newSpan(c, "api.providerLLM")
	defer func() { spanEnd("rendered provider LLM partial", err) }()

	// Parse the LLM search query from the request
	in = &api.LLMSearchQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse LLM search query"))
		return
	}

	// Fetch the LLM from the provider
	if info, err = s.inference.ModelInfo(ctx, in.Slug); err != nil {
		if errors.Is(err, ai.ErrModelNotFound) {
			c.JSON(http.StatusNotFound, api.Error("LLM not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not fetch LLM info"))
		return
	}

	// Convert the model info to an API response
	out = &api.LLM{
		Name:        info.Name,
		Description: info.Description,
		Slug:        info.Slug,
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/registry/partials/create.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}
