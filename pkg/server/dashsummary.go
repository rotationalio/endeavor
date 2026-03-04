package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

var defaultMainDashboardNewestAgents = 5

func (s *Server) RetrieveMainDashboardSummary(c *gin.Context) {
	ctx, span := Span(c, "api.retrieveMainDashboardSummary")
	defer span.End()

	model, err := s.store.RetrieveMainDashboardSummary(ctx, defaultMainDashboardNewestAgents)
	if err != nil {
		log.Error().Err(err).Msg("could not retrieve main dashboard summary")
		return
	}

	out, err := api.NewMainDashboardSummary(model)
	if err != nil {
		log.Error().Err(err).Msg("could not convert main dashboard summary to the api type")
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/dashboard/partials/dashsummary.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}
