package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/rotationalio/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListModelResults(c *gin.Context) {
	var (
		err    error
		in     *api.ModelResultListQuery
		runID  ulid.ULID
		cursor *models.ULIDCursor
		page   *models.ModelResultPage
		out    *api.ModelResultList
	)

	// Parse the run ID from the URL parameters
	if runID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("run not found"))
		return
	}

	// Parse the URL parameters from the input request
	in = &api.ModelResultListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse model result list query"))
		return
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the list of model results from the store
	if page, err = s.store.ListModelResults(c.Request.Context(), runID, ulid.Null, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list model results"))
		return
	}

	// Convert the model result page to an API response
	if out, err = api.NewModelResultList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process model result list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/model_results/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}
