package server

// JSON-only APIv2 model routes and handlers.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Model Handlers
//=============================================================================

// ListModels returns a paginated list of models.
func (s *Server) ListModels(ctx context.Context, c *gin.Context) (err *errors.HTTPError) {
	var out *api.ModelList
	if out, err = s.fetchModelList(ctx, c, ulid.Zero); err != nil {
		return err
	}

	c.JSON(http.StatusOK, out)
	return nil
}

// fetchModelList loads models, optionally scoped to a parent provider.
func (s *Server) fetchModelList(ctx context.Context, c *gin.Context, providerID ulid.ULID) (*api.ModelList, *errors.HTTPError) {
	var (
		err         error
		query       *api.ModelListQuery
		queryFilter filter.ListFilter
		models      []*models.Model
	)

	query = &api.ModelListQuery{}
	if err = c.BindQuery(query); err != nil {
		return nil, api.Error(http.StatusBadRequest, err, "could not parse model list query")
	}

	// TODO: allow API to specify a query param to include restricted models for pages that display them.
	// TODO: update to use the filter.Is operator when added to tidal.
	queryFilter = query.Filter(DefaultListOrder).Where("restricted", filter.Eq, false)
	if !providerID.IsZero() {
		if f, ok := queryFilter.(*filter.Filter); ok {
			queryFilter = f.Where("provider_id", filter.Eq, providerID)
		}
	}

	if models, err = s.storev2.ListModels(ctx, queryFilter); err != nil {
		return nil, s.ReplyStoreError(err, "model")
	}

	return api.NewModelList(models, &query.PageQuery), nil
}

// CreateModel creates a new model.
func (s *Server) CreateModel(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err   error
		in    *api.Model
		model *models.Model
	)

	in = &api.Model{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse model data")
	}

	if err = in.Validate(true); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate model data")
	}

	if model, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process model data")
	}

	if err = s.storev2.CreateModel(ctx, model); err != nil {
		return s.ReplyStoreError(err, "model")
	}

	c.JSON(http.StatusCreated, api.NewModel(model))
	return nil
}

// RetrieveModel returns a single model by ID.
func (s *Server) RetrieveModel(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
		out *models.Model
	)

	if id, herr = s.ParseULID(c, "id"); herr != nil {
		return herr
	}

	if out, err = s.storev2.RetrieveModel(ctx, id); err != nil {
		return s.ReplyStoreError(err, "model")
	}

	c.JSON(http.StatusOK, api.NewModel(out))
	return nil
}

// UpdateModel updates an existing model.
func (s *Server) UpdateModel(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err   error
		id    ulid.ULID
		in    *api.Model
		model *models.Model
	)

	if id, herr = s.ParseULID(c, "id"); herr != nil {
		return herr
	}

	in = &api.Model{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse model data")
	}

	if herr = s.CheckIDMatch(id, in.ID); herr != nil {
		return herr
	}

	if err = in.Validate(false); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate model data")
	}

	if model, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process model data")
	}

	if err = s.storev2.UpdateModel(ctx, model); err != nil {
		return s.ReplyStoreError(err, "model")
	}

	c.JSON(http.StatusOK, api.NewModel(model))
	return nil
}

// DeleteModel deletes a model by ID.
func (s *Server) DeleteModel(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
	)

	if id, herr = s.ParseULID(c, "id"); herr != nil {
		return herr
	}

	if err = s.storev2.DeleteModel(ctx, id); err != nil {
		return s.ReplyStoreError(err, "model")
	}

	c.Status(http.StatusNoContent)
	return nil
}
