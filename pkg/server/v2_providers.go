package server

// JSON-only APIv2 provider routes and handlers.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Provider Handlers
//=============================================================================

// ListProviders returns a paginated list of providers.
func (s *Server) ListProviders(c *gin.Context) {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.listProviders")
	defer func() { spanEnd("listed providers", err) }()

	query := &api.ProviderListQuery{}
	if !s.BindQuery(c, query, "could not parse provider list query") {
		return
	}

	providers, err := s.storev2.ListProviders(ctx, query.Filter(DefaultListOrder))
	if err != nil {
		s.ReplyStoreError(c, err, "provider already exists", "could not list providers")
		return
	}

	c.JSON(http.StatusOK, api.NewProviderList(providers, &query.PageQuery))
}

// CreateProvider creates a new provider.
func (s *Server) CreateProvider(c *gin.Context) {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.createProvider")
	defer func() { spanEnd("created provider", err) }()

	in := &api.Provider{}
	if !s.BindJSON(c, in, "could not parse provider data") {
		return
	}
	if err = in.Validate(true); err != nil {
		s.ReplyValidationError(c, err)
		return
	}

	provider, err := in.Model()
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process provider data"))
		return
	}

	if err = s.storev2.CreateProvider(ctx, provider); err != nil {
		s.ReplyStoreError(c, err, "provider already exists", "could not create provider")
		return
	}

	c.JSON(http.StatusCreated, api.NewProvider(provider))
}

// RetrieveProvider returns a single provider by ID.
func (s *Server) RetrieveProvider(c *gin.Context) {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.retrieveProvider")
	defer func() { spanEnd("retrieved provider", err) }()

	id, ok := s.ParseULID(c, "id")
	if !ok {
		return
	}

	provider, ok := s.retrieveProviderByID(ctx, c, id)
	if !ok {
		return
	}

	c.JSON(http.StatusOK, api.NewProvider(provider))
}

// UpdateProvider updates an existing provider.
func (s *Server) UpdateProvider(c *gin.Context) {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.updateProvider")
	defer func() { spanEnd("updated provider", err) }()

	pathID, ok := s.ParseULID(c, "id")
	if !ok {
		return
	}

	in := &api.Provider{}
	if !s.BindJSON(c, in, "could not parse provider data") {
		return
	}
	if !s.CheckIDMatch(c, pathID, in.ID) {
		return
	}
	if err = in.Validate(false); err != nil {
		s.ReplyValidationError(c, err)
		return
	}

	provider, err := in.Model()
	if err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process provider data"))
		return
	}

	if err = s.storev2.UpdateProvider(ctx, provider); err != nil {
		s.ReplyStoreError(c, err, "provider already exists", "could not update provider")
		return
	}

	c.JSON(http.StatusOK, api.NewProvider(provider))
}

// DeleteProvider deletes a provider by ID.
func (s *Server) DeleteProvider(c *gin.Context) {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.deleteProvider")
	defer func() { spanEnd("deleted provider", err) }()

	id, ok := s.ParseULID(c, "id")
	if !ok {
		return
	}

	if err = s.storev2.DeleteProvider(ctx, id); err != nil {
		s.ReplyStoreError(c, err, "cannot delete provider because other records depend on it", "could not delete provider")
		return
	}

	c.Status(http.StatusNoContent)
}

// ListProviderModels returns models for a provider.
func (s *Server) ListProviderModels(c *gin.Context) {
	var err error
	ctx, _, spanEnd := newSpan(c, "api.v2.listProviderModels")
	defer func() { spanEnd("listed provider models", err) }()

	providerID, ok := s.ParseULID(c, "id")
	if !ok {
		return
	}

	if _, ok = s.retrieveProviderByID(ctx, c, providerID); !ok {
		return
	}

	out, ok := s.fetchModelList(ctx, c, providerID)
	if !ok {
		return
	}

	c.JSON(http.StatusOK, out)
}

//=============================================================================
// Provider Helpers
//=============================================================================

// retrieveProviderByID loads a provider for nested routes that filter by parent ID.
func (s *Server) retrieveProviderByID(ctx context.Context, c *gin.Context, id ulid.ULID) (*models.Provider, bool) {
	provider, err := s.storev2.RetrieveProvider(ctx, id)
	if err != nil {
		s.ReplyStoreError(c, err, "provider already exists", "could not retrieve provider")
		return nil, false
	}
	return provider, true
}
