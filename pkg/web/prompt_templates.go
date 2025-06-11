package web

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/rotationalio/endeavor/pkg/web/api/v1"
	"github.com/rotationalio/endeavor/pkg/web/htmx"
	"github.com/rotationalio/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListPromptTemplates(c *gin.Context) {
	var (
		err    error
		in     *api.PromptTemplateListQuery
		taskID ulid.ULID
		cursor *models.ULIDCursor
		page   *models.PromptTemplatePage
		out    *api.PromptTemplateList
	)

	// Parse the task ID from the URL parameters
	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	// Parse the URL parameters from the input request
	in = &api.PromptTemplateListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse prompt template list query"))
		return
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the list of prompt templates from the store
	if page, err = s.store.ListPromptTemplates(c.Request.Context(), taskID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list prompt templates"))
		return
	}

	// Convert the prompt template page to an API response
	if out, err = api.NewPromptTemplateList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process prompt template list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/prompt_templates/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) CreatePromptTemplate(c *gin.Context) {
	var (
		err    error
		in     *api.PromptTemplate
		out    *api.PromptTemplate
		taskID ulid.ULID
		prompt *models.PromptTemplate
	)

	// Parse the task ID from the URL parameters
	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	// Bind the request body to the prompt template model
	in = &api.PromptTemplate{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse prompt template data"))
		return
	}

	// Validate the prompt template
	if err = in.Validate(true); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert the API prompt template to a store model
	if prompt, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not convert prompt template to model"))
		return
	}
	prompt.TaskID = taskID

	// Create the prompt template in the store
	if err = s.store.CreatePromptTemplate(c.Request.Context(), prompt); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create prompt template"))
		return
	}

	// Handle HTMX requests
	if htmx.IsHTMXRequest(c) {
		htmx.Trigger(c, htmx.PromptTemplateCreated)
		return
	}

	// Convert the prompt template to the API type
	if out, err = api.NewPromptTemplate(prompt); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve prompt template"))
		return
	}

	c.JSON(http.StatusCreated, out)
}

func (s *Server) GetPromptTemplate(c *gin.Context) {
	var (
		err    error
		id     ulid.ULID
		out    *api.PromptTemplate
		prompt *models.PromptTemplate
	)

	// Parse the ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("prompt template not found"))
		return
	}

	// Fetch the prompt template from the store
	if prompt, err = s.store.GetPromptTemplate(c.Request.Context(), id); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("prompt template not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve prompt template"))
		return
	}

	// Convert the prompt template to the API type
	if out, err = api.NewPromptTemplate(prompt); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process prompt template request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/prompt_templates/detail.html",
	})
}

func (s *Server) UpdatePromptTemplate(c *gin.Context) {
	var (
		err    error
		id     ulid.ULID
		in     *api.PromptTemplate
		out    *api.PromptTemplate
		prompt *models.PromptTemplate
	)

	// Parse the ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("prompt template not found"))
		return
	}

	// Bind the request body to the prompt template model
	in = &api.PromptTemplate{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse prompt template data"))
		return
	}

	// ID in the request must match the URL parameter
	if err = checkULIDMatch(in.ID, id); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	// Validate the prompt template
	if err = in.Validate(false); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Update the prompt template in the store
	if prompt, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update prompt template"))
		return
	}

	// Update the prompt template in the store
	if err = s.store.UpdatePromptTemplate(c.Request.Context(), prompt); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("prompt template not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update prompt template"))
		return
	}

	// Convert the updated prompt template to the API type
	if out, err = api.NewPromptTemplate(prompt); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process updated prompt template"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/prompt_templates/detail.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) DeletePromptTemplate(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)

	// Parse the ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("prompt template not found"))
		return
	}

	// Delete the prompt template from the store
	if err = s.store.DeletePromptTemplate(c.Request.Context(), id); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("prompt template not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete prompt template"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		HTMLData: scene.Scene{"PromptTemplateID": id.String()},
		JSONData: api.Reply{Success: true},
		HTMLName: "partials/prompt_templates/delete.html",
	})
}
