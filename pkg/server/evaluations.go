package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/api/v2/paging"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

// HTMX only endpoint to display evaluation feedback for each reviewer.
// TODO: implement based on the v1 handler using the new v2 reviews/scores system.
func (s *Server) ListEvaluations(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		out *api.EvaluationList
	)

	// TODO: this is just a stub handler with an empty list returned.
	out = &api.EvaluationList{
		Page: &paging.Page{
			PageSize: 50,
			Offset:   0,
		},
		Metrics:     []*api.Metric{},
		Generations: []*api.Generation{},
	}

	c.HTML(
		http.StatusOK,
		"studio/evaluations/partials/management.html",
		scene.New(c).WithAPIData(out),
	)
	return nil
}
