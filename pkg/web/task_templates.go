package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/rotationalio/endeavor/pkg/web/scene"
)

func (s *Server) ListTaskTemplates(c *gin.Context) {
	var (
		err    error
		in     *api.TaskTemplateListQuery
		cursor *models.ULIDCursor
		page   *models.TaskTemplatePage
		out    *api.TaskTemplateList
	)

	// Parse the URL parameters from the input request
	in = &api.TaskTemplateListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse task template list query"))
		return
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the list of task templates from the store
	if page, err = s.store.ListTaskTemplates(c.Request.Context(), cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list task templates"))
		return
	}

	if out, err = api.NewTaskTemplateList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process task templates list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/task_templates/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}
