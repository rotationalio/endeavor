package server

// JSON-only APIv2 provider routes and handlers.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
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
		in       *api.ProviderCreate
		provider *models.Provider
		credID   ulid.ULID
	)

	in = &api.ProviderCreate{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider data")
	}

	if err = in.Validate(true); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate provider data")
	}

	if provider, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process provider data")
	}

	if in.Credentials != nil {
		if credID, err = coffer.StoreCredentials(ctx, coffer.ProviderCredentialsNamespace, in.Credentials); err != nil {
			return api.Error(http.StatusInternalServerError, err, "could not store provider credentials")
		}
		provider.Credentials = ulid.NullULID{ULID: credID, Valid: true}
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
		err       error
		id        ulid.ULID
		in        *api.Provider
		provider  *models.Provider
		current   *models.Provider
		oldCredID ulid.NullULID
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

	if verr := in.Validate(false); verr != nil {
		if vlist, ok := verr.(errors.ValidationErrors); ok {
			err = errors.ValidationError(err, vlist...)
		} else {
			err = errors.ValidationError(err, errors.IncorrectField("provider", verr.Error()))
		}
	}
	if err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate provider data")
	}

	if current, err = s.storev2.RetrieveProvider(ctx, id); err != nil {
		return s.ReplyStoreError(err, "provider")
	}
	oldCredID = current.Credentials

	if provider, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process provider data")
	}
	provider.Credentials = oldCredID
	provider.UsageID = current.UsageID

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

// SetProviderCredentials rotates credentials for a provider.
func (s *Server) SetProviderCredentials(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err       error
		id        ulid.ULID
		in        *client.Credentials
		credID    ulid.ULID
		provider  *models.Provider
		oldCredID ulid.NullULID
	)

	if id, herr = s.ParseULID(c, "id"); herr != nil {
		return herr
	}

	in = &client.Credentials{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse credentials data")
	}

	if err = in.ValidateFor("credentials"); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate credentials data")
	}

	if provider, err = s.storev2.RetrieveProvider(ctx, id); err != nil {
		return s.ReplyStoreError(err, "provider")
	}
	oldCredID = provider.Credentials

	if credID, err = coffer.ReplaceCredentials(ctx, coffer.ProviderCredentialsNamespace, oldCredID.ULID, in); err != nil {
		// If the replacement credentials are not stored, return an error.
		if credID == ulid.Zero {
			return api.Error(http.StatusInternalServerError, err, "could not store provider credentials")
		}
		// Record a span event for old credentials deletion failure; do not block updating the provider.
		if span := trace.SpanFromContext(ctx); span != nil {
			span.AddEvent("coffer.ReplaceCredentials.delete_error", trace.WithAttributes(
				attribute.String("error", err.Error()),
				attribute.String("provider_id", id.String()),
				attribute.String("old_cred_id", oldCredID.ULID.String()),
				attribute.String("new_cred_id", credID.String()),
			))
		}
	}

	provider.Credentials = ulid.NullULID{ULID: credID, Valid: true}
	if err = s.storev2.UpdateProvider(ctx, provider); err != nil {
		return s.ReplyStoreError(err, "provider")
	}

	c.JSON(http.StatusOK, api.NewProvider(provider))
	return nil
}
