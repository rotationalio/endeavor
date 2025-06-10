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

func (s *Server) ListModels(c *gin.Context) {
	var (
		err    error
		in     *api.ModelListQuery
		cursor *models.ULIDCursor
		page   *models.ModelPage
		out    *api.ModelList
	)

	// Parse the URL parameters from the input request
	in = &api.ModelListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse model list query"))
		return
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the list of models from the store
	if page, err = s.store.ListModels(c.Request.Context(), cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list models"))
		return
	}

	// Convert the model page to an API response
	if out, err = api.NewModelList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process model list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/models/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) CreateModel(c *gin.Context) {
	var (
		err   error
		in    *api.Model
		model *models.Model
	)

	// Bind the request body to the model
	in = &api.Model{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse model data"))
		return
	}

	// Validate the model input
	if err = in.Validate(true); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Create the model in the store
	model = in.Model()
	if err = s.store.CreateModel(c.Request.Context(), model); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create model"))
		return
	}

	// Handle HTMX requests
	if htmx.IsHTMXRequest(c) {
		htmx.Trigger(c, htmx.ModelCreated)
		return
	}

	c.JSON(http.StatusCreated, api.NewModel(model))
}

func (s *Server) GetModel(c *gin.Context) {
	var (
		err   error
		id    ulid.ULID
		model *models.Model
		out   *api.Model
	)

	// Parse the model ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("model not found"))
		return
	}

	// Fetch the model from the store
	if model, err = s.store.GetModel(c.Request.Context(), id); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("model not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve model"))
		return
	}

	out = api.NewModel(model)
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/models/detail.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) UpdateModel(c *gin.Context) {
	var (
		err   error
		id    ulid.ULID
		in    *api.Model
		out   *api.Model
		model *models.Model
	)

	// Parse the model ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("model not found"))
		return
	}

	// Bind the request body to the model input
	in = &api.Model{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse model data"))
		return
	}

	// ID in the request must match the URL parameter
	if err = checkULIDMatch(in.ID, id); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	// Validate the model input
	if err = in.Validate(false); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Update the model in the store
	model = in.Model()
	if err = s.store.UpdateModel(c.Request.Context(), model); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("model not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update model"))
		return
	}

	out = api.NewModel(model)
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/models/detail.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) DeleteModel(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)

	// Parse the model ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("model not found"))
		return
	}

	// Delete the model from the store
	if err = s.store.DeleteModel(c.Request.Context(), id); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("model not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete model"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		HTMLData: scene.Scene{"ModelID": id.String()},
		JSONData: api.Reply{Success: true},
		HTMLName: "partials/models/delete.html",
	})
}
