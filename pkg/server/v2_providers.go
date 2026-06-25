package server

// JSON-only APIv2 provider routes and handlers.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Provider Handlers
//=============================================================================

// ListProviders returns a paginated list of providers.
func (s *Server) ListProviders(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err error
		in  *api.ProviderListQuery
		out []*models.Provider
	)

	in = &api.ProviderListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider list query")
	}

	if out, err = s.storev2.ListProviders(ctx, in.Filter(DefaultListOrder)); err != nil {
		return s.ReplyStoreError(err, "provider")
	}

	c.JSON(http.StatusOK, api.NewProviderList(out, &in.PageQuery))
	return nil
}

// CreateProvider creates a new provider.
func (s *Server) CreateProvider(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err      error
		in       *api.Provider
		provider *models.Provider
	)

	in = &api.Provider{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider data")
	}

	if err = in.Validate(true); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate provider data")
	}

	if provider, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process provider data")
	}

	if err = s.storev2.CreateProvider(ctx, provider); err != nil {
		return s.ReplyStoreError(err, "provider")
	}

	c.JSON(http.StatusCreated, api.NewProvider(provider))
	return nil
}

// RetrieveProvider returns a single provider by ID.
func (s *Server) RetrieveProvider(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
		out *models.Provider
	)

	if id, herr = s.ParseULID(c, "id"); herr != nil {
		return herr
	}

	if out, err = s.storev2.RetrieveProvider(ctx, id); err != nil {
		return s.ReplyStoreError(err, "provider")
	}

	c.JSON(http.StatusOK, api.NewProvider(out))
	return nil
}

// UpdateProvider updates an existing provider.
func (s *Server) UpdateProvider(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err      error
		id       ulid.ULID
		in       *api.Provider
		provider *models.Provider
	)

	if id, herr = s.ParseULID(c, "id"); herr != nil {
		return herr
	}

	in = &api.Provider{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider data")
	}

	if herr = s.CheckIDMatch(id, in.ID); herr != nil {
		return herr
	}

	if err = in.Validate(false); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate provider data")
	}

	if provider, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process provider data")
	}

	if err = s.storev2.UpdateProvider(ctx, provider); err != nil {
		return s.ReplyStoreError(err, "provider")
	}

	c.JSON(http.StatusOK, api.NewProvider(provider))
	return nil
}

// DeleteProvider deletes a provider by ID.
func (s *Server) DeleteProvider(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  ulid.ULID
	)

	if id, herr = s.ParseULID(c, "id"); herr != nil {
		return herr
	}

	if err = s.storev2.DeleteProvider(ctx, id); err != nil {
		return s.ReplyStoreError(err, "provider")
	}

	c.Status(http.StatusNoContent)
	return nil
}

// ListProviderModels returns models for a provider.
func (s *Server) ListProviderModels(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err    error
		id     ulid.ULID
		exists bool
		out    *api.ModelList
	)

	if id, herr = s.ParseULID(c, "id"); herr != nil {
		return herr
	}

	// Check if the provider exists.
	if exists, err = s.storev2.ProviderExists(ctx, id); err != nil {
		return s.ReplyStoreError(err, "provider")
	} else if !exists {
		return api.Error(http.StatusNotFound, errors.ErrNotFound, "provider not found")
	}

	if out, herr = s.fetchModelList(ctx, c, id); herr != nil {
		return herr
	}

	c.JSON(http.StatusOK, out)
	return nil
}
