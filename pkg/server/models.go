package server

// JSON-only APIv2 model routes and handlers.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Model Handlers
//=============================================================================

// ListModels returns a paginated list of models. Does not return restricted models.
func (s *Server) ListModels(ctx context.Context, c *gin.Context) (err *errors.HTTPError) {
	var out *api.ModelList
	if out, err = s.fetchModelListUnrestrictedOnly(ctx, c, nil); err != nil {
		return err
	}

	// TODO: HTMX negotiation for models
	c.JSON(http.StatusOK, out)
	return nil
}

// fetchModelListUnrestrictedOnly loads models, optionally scoped to a parent
// provider. The provider identifier may be a ULID or slug, or nil. Does not
// return restricted models. Errors returned are wrapped in [errors.HTTPError]
// response so callers may return them directly to the user.
func (s *Server) fetchModelListUnrestrictedOnly(ctx context.Context, c *gin.Context, providerID any) (*api.ModelList, *errors.HTTPError) {
	var (
		query        *api.ModelListQuery
		queryFilter  *filter.Filter
		err          error
		providerULID ulid.ULID
		modelRows    []*models.Model
	)

	query = &api.ModelListQuery{}
	if err = c.BindQuery(query); err != nil {
		return nil, api.Error(http.StatusBadRequest, err, "could not parse model list query")
	}

	var (
		filterByProvider bool
		providerResolved bool
	)
	switch id := providerID.(type) {
	case nil:
		filterByProvider = false
	case ulid.ULID:
		filterByProvider = !id.IsZero()
	case string:
		filterByProvider = id != ""
	default:
		// fallback to [storev2.ProviderExists] to handle any other types
		filterByProvider = true
	}

	var out *api.ModelList
	if err := s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		// TODO: use [filter.Is] when it is implemented in tidal
		queryFilter = query.Filter(DefaultListOrder).Where("restricted", filter.Eq, false)

		if filterByProvider {
			if providerULID, err = tx.ProviderExists(providerID); err != nil {
				return err
			}
			if providerULID.IsZero() {
				return errors.ErrNotFound
			}
			providerResolved = true
			// TODO: use [filter.Is] when it is implemented in tidal
			queryFilter = queryFilter.Where("provider_id", filter.Eq, providerULID)
		}

		var cursor tidal.Cursor[*models.Model]
		if cursor, err = tx.ListModels(queryFilter); err != nil {
			return err
		}
		defer cursor.CloseRows()
		if modelRows, err = cursor.List(); err != nil {
			return err
		}
		out = api.NewModelList(modelRows, &query.PageQuery)
		return nil
	}); err != nil {
		if filterByProvider && !providerResolved {
			if errors.Is(err, errors.ErrNotFound) {
				return nil, api.Error(http.StatusNotFound, err, "provider not found")
			}
			return nil, s.ReplyStoreError(err, resource.Provider)
		}
		return nil, s.ReplyStoreError(err, resource.Model)
	}

	return out, nil
}

// CreateModel creates a new model.
// TODO: can the user create models via the API? If not, this needs to be removed.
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

	if err = in.Validate(http.MethodPost); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate model data")
	}

	if model, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process model data")
	}

	if err = s.store.CreateModel(ctx, model); err != nil {
		return s.ReplyStoreError(err, resource.Model)
	}

	c.JSON(http.StatusCreated, api.NewModel(model))
	return nil
}

// RetrieveModel returns a single model by ID.
func (s *Server) RetrieveModel(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  any
		out *models.Model
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if out, err = s.store.RetrieveModel(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Model)
	}

	c.JSON(http.StatusOK, api.NewModel(out))
	return nil
}

// UpdateModel updates an existing model.
// TODO: can the user update models via the API? If not, this needs to be removed.
func (s *Server) UpdateModel(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err   error
		id    any
		in    *api.Model
		model *models.Model
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	in = &api.Model{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse model data")
	}

	if err = in.Validate(http.MethodPut); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate model data")
	}

	if model, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process model data")
	}

	model.SetIdentifier(id)
	if err = s.store.UpdateModel(ctx, model); err != nil {
		return s.ReplyStoreError(err, resource.Model)
	}

	c.JSON(http.StatusOK, api.NewModel(model))
	return nil
}

// DeleteModel deletes a model by ID.
func (s *Server) DeleteModel(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		id  any
		err error
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.DeleteModel(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Model)
	}

	c.Status(http.StatusNoContent)
	return nil
}
