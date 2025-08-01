package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListWorkflows(c *gin.Context) {
	var (
		err    error
		cursor *models.ULIDCursor
		page   *models.WorkflowPage
		in     *api.WorkflowListQuery
		out    *api.WorkflowList
	)

	// Parse the list query parameters
	in = &api.WorkflowListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse workflow list query"))
		return
	}

	// Fetch the workflows from the store
	if page, err = s.store.ListWorkflows(c.Request.Context(), cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list workflows"))
		return
	}

	if out, err = api.NewWorkflowList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process workflow data"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/workflows/list.html",
	})
}

func (s *Server) CreateWorkflow(c *gin.Context) {
	var (
		err error
		in  *api.Workflow
	)

	// Bind the incoming JSON to the Workflow struct
	if err = c.ShouldBindJSON(&in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("invalid workflow data"))
		return
	}

	// Convert the API type to the database model
	model := in.ToModel()

	// Create the workflow in the store
	if err = s.store.CreateWorkflow(c.Request.Context(), model); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create workflow"))
		return
	}

	c.Negotiate(http.StatusCreated, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     in,
		HTMLName: "partials/workflows/detail.html",
	})
}

func (s *Server) GetWorkflow(c *gin.Context) {
	var (
		err      error
		id       ulid.ULID
		workflow *models.Workflow
		out      *api.Workflow
	)

	// Parse the workflow ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("invalid workflow ID"))
		return
	}

	// Fetch the workflow from the store
	if workflow, err = s.store.GetWorkflow(c.Request.Context(), id); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get workflow"))
		return
	}

	if out, err = api.NewWorkflow(workflow); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process workflow data"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/workflows/detail.html",
	})
}

func (s *Server) UpdateWorkflow(c *gin.Context) {
	var (
		err      error
		id       ulid.ULID
		in       *api.Workflow
		workflow *models.Workflow
		out      *api.Workflow
	)

	// Parse the workflow ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("invalid workflow ID"))
		return
	}

	// Bind the incoming JSON to the Workflow struct
	if err = c.ShouldBindJSON(&in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("invalid workflow data"))
		return
	}

	// Convert the API type to the database model
	if workflow = in.ToModel(); workflow == nil {
		c.JSON(http.StatusBadRequest, api.Error("invalid workflow data"))
		return
	}
	workflow.ID = id

	// Update the workflow in the store
	if err = s.store.UpdateWorkflow(c.Request.Context(), workflow); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update workflow"))
		return
	}

	if out, err = api.NewWorkflow(workflow); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process workflow data"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/workflows/detail.html",
	})
}

func (s *Server) DeleteWorkflow(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)

	// Parse the workflow ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("invalid workflow ID"))
		return
	}

	// Delete the workflow from the store
	if err = s.store.DeleteWorkflow(c.Request.Context(), id); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete workflow"))
		return
	}

	c.Status(http.StatusNoContent)
}
