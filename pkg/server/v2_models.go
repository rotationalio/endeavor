package server

// JSON-only APIv2 model routes and handlers.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Model Handlers
//=============================================================================

// ListModels returns a paginated list of models.
func (s *Server) ListModels(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.listModels")
	defer func() { spanEnd("listed models", err) }()

	out, ok := s.fetchModelList(ctx, c, ulid.ULID{})
	if !ok {
		return
	}

	c.JSON(http.StatusOK, out)
}

// CreateModel creates a new model.
func (s *Server) CreateModel(c *gin.Context) {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.createModel")
	defer func() { spanEnd("created model", err) }()

	in := &api.Model{}
	if !s.BindJSON(c, in, "could not parse model data") {
		return
	}
	if err = in.Validate(true); err != nil {
		s.ReplyValidationError(c, err)
		return
	}

	model, err := in.Model()
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process model data"))
		return
	}

	if err = s.storev2.CreateModel(ctx, model); err != nil {
		s.ReplyStoreError(c, err, "model already exists", "could not create model")
		return
	}

	c.JSON(http.StatusCreated, api.NewModel(model))
}

// RetrieveModel returns a single model by ID.
func (s *Server) RetrieveModel(c *gin.Context) {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.retrieveModel")
	defer func() { spanEnd("retrieved model", err) }()

	id, ok := s.ParseULID(c, "id")
	if !ok {
		return
	}

	model, err := s.storev2.RetrieveModel(ctx, id)
	if err != nil {
		s.ReplyStoreError(c, err, "model already exists", "could not retrieve model")
		return
	}

	c.JSON(http.StatusOK, api.NewModel(model))
}

// UpdateModel updates an existing model.
func (s *Server) UpdateModel(c *gin.Context) {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.updateModel")
	defer func() { spanEnd("updated model", err) }()

	pathID, ok := s.ParseULID(c, "id")
	if !ok {
		return
	}

	in := &api.Model{}
	if !s.BindJSON(c, in, "could not parse model data") {
		return
	}
	if !s.CheckIDMatch(c, pathID, in.ID) {
		return
	}
	if err = in.Validate(false); err != nil {
		s.ReplyValidationError(c, err)
		return
	}

	model, err := in.Model()
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process model data"))
		return
	}

	if err = s.storev2.UpdateModel(ctx, model); err != nil {
		s.ReplyStoreError(c, err, "model already exists", "could not update model")
		return
	}

	c.JSON(http.StatusOK, api.NewModel(model))
}

// DeleteModel deletes a model by ID.
func (s *Server) DeleteModel(c *gin.Context) {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.deleteModel")
	defer func() { spanEnd("deleted model", err) }()

	id, ok := s.ParseULID(c, "id")
	if !ok {
		return
	}

	if err = s.storev2.DeleteModel(ctx, id); err != nil {
		s.ReplyStoreError(c, err, "cannot delete model because other records depend on it", "could not delete model")
		return
	}

	c.Status(http.StatusNoContent)
}

//=============================================================================
// Model Helpers
//=============================================================================

// fetchModelList loads models, optionally scoped to a parent provider.
func (s *Server) fetchModelList(ctx context.Context, c *gin.Context, providerID ulid.ULID) (*api.ModelList, bool) {
	query := &api.ModelListQuery{}
	if !s.BindQuery(c, query, "could not parse model list query") {
		return nil, false
	}

	listFilter := query.Filter(DefaultListOrder)
	if !providerID.IsZero() {
		if f, ok := listFilter.(*filter.Filter); ok {
			f.Where("provider_id", filter.Eq, providerID)
		}
	}

	models, err := s.storev2.ListModels(ctx, listFilter)
	if err != nil {
		s.ReplyStoreError(c, err, "model already exists", "could not list models")
		return nil, false
	}

	return api.NewModelList(models, &query.PageQuery), true
}
