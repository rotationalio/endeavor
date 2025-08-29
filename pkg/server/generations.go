package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListGenerations(c *gin.Context) {
	var (
		err          error
		in           *api.GenerationtListQuery
		experimentID ulid.ULID
		cursor       *models.ULIDCursor
		page         *models.GenerationPage
		out          *api.GenerationList
	)

	// Parse the experiment ID from the URL parameters
	if experimentID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("run not found"))
		return
	}

	// Parse the URL parameters from the input request
	in = &api.GenerationtListQuery{}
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
	if page, err = s.store.ListGenerations(c.Request.Context(), experimentID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list model results"))
		return
	}

	// Convert the model result page to an API response
	if out, err = api.NewGenerationList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process model result list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/generations/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) GetGeneration(c *gin.Context) {
	var (
		err        error
		id         ulid.ULID
		generation *models.Generation
		out        *api.Generation
	)

	// Parse the generation ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("experiment not found"))
		return
	}

	// Fetch the generation from the store
	if generation, err = s.store.GetGeneration(c.Request.Context(), id); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not get generation"))
		return
	}

	if out, err = api.NewGeneration(generation); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process generation request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/generations/detail.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) UpdateGeneration(c *gin.Context) {
	var (
		err        error
		id         ulid.ULID
		in         *api.Generation
		out        *api.Generation
		generation *models.Generation
	)

	// Parse the generation ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("generation not found"))
		return
	}

	// Bind the request body to the generation input
	in = &api.Generation{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse generation data"))
		return
	}

	// ID in the request must match the URL parameter
	if err = checkULIDMatch(in.ID, id); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error(err))
		return
	}

	// Validate the generation input
	if err = in.Validate(false); err != nil {
		c.Error(err)
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Convert the API type to the database model
	if generation, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not convert generation data"))
		return
	}

	// Update the generation in the store
	if err = s.store.UpdateGeneration(c.Request.Context(), generation); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update generation"))
		return
	}

	// Convert the generation back to the API type
	if out, err = api.NewGeneration(generation); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process updated generation"))
		return
	}

	c.JSON(http.StatusOK, out)
}
