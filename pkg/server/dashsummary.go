package server

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/x/rlog"
)

var defaultMainDashboardNewestAgents = 5

func (s *Server) RetrieveMainDashboardSummary(c *gin.Context) {
	ctx, span := Span(c, "api.retrieveMainDashboardSummary")
	defer span.End()

	model, err := s.store.RetrieveMainDashboardSummary(ctx, defaultMainDashboardNewestAgents)
	if err != nil {
		rlog.ErrorAttrs(ctx, "could not retrieve main dashboard summary", slog.Any("err", err))
		return
	}

	out, err := api.NewMainDashboardSummary(model)
	if err != nil {
		rlog.ErrorAttrs(ctx, "could not convert main dashboard summary to the api type", slog.Any("err", err))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/dashboard/partials/dashsummary.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}
