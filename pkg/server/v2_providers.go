package server

// JSON-only APIv2 provider routes and handlers.

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	storev2 "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal/filter"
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

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     api.NewProvider(out),
		HTMLName: "workspace/providers/partials/single.html",
		HTMLData: scene.New(c).WithAPIData(api.NewProvider(out)),
	})
	return nil
}

// UpdateProvider updates an existing provider.
func (s *Server) UpdateProvider(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err      error
		id       ulid.ULID
		in       *api.Provider
		provider *models.Provider
		current  *models.Provider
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

	if provider, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process provider data")
	}

	if err = s.storev2.WithTx(ctx, nil, func(tx *storev2.Txn) error {
		if current, err = tx.RetrieveProvider(id); err != nil {
			return err
		}
		provider.Credentials = current.Credentials
		provider.UsageID = current.UsageID
		return tx.UpdateProvider(provider)
	}); err != nil {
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
		err              error
		id               ulid.ULID
		in               *api.ModelListQuery
		listErrIsModelOp bool
		models           []*models.Model
		queryFilter      filter.ListFilter
	)

	if id, herr = s.ParseULID(c, "id"); herr != nil {
		return herr
	}

	in = &api.ModelListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse model list query")
	}

	queryFilter = in.Filter(DefaultListOrder)
	if f, ok := queryFilter.(*filter.Filter); ok {
		queryFilter = f.Where("provider_id", filter.Eq, id)
	}

	if err = s.storev2.WithReadOnly(ctx, func(tx *storev2.Txn) error {
		var exists bool
		if exists, err = tx.ProviderExists(id); err != nil {
			return err
		}

		if !exists {
			return errors.ErrNotFound
		}

		cursor, cerr := tx.ListModels(queryFilter)
		if cerr != nil {
			listErrIsModelOp = true
			return cerr
		}
		defer cursor.CloseRows()

		if models, cerr = cursor.List(); cerr != nil {
			listErrIsModelOp = true
			return cerr
		}
		return nil
	}); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return api.Error(http.StatusNotFound, errors.ErrNotFound, "provider not found")
		}

		if listErrIsModelOp {
			return s.ReplyStoreError(err, "model")
		}
		return s.ReplyStoreError(err, "provider")
	}

	c.JSON(http.StatusOK, api.NewModelList(models, &in.PageQuery))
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

	if credID, err = coffer.StoreCredentials(ctx, coffer.ProviderCredentialsNamespace, in); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not store provider credentials")
	}

	if err = s.storev2.WithTx(ctx, nil, func(tx *storev2.Txn) error {
		if provider, err = tx.RetrieveProvider(id); err != nil {
			return err
		}

		if provider.Credentials != oldCredID {
			return errors.ErrCASFailed
		}

		provider.Credentials = ulid.NullULID{ULID: credID, Valid: true}
		return tx.UpdateProvider(provider)
	}); err != nil {
		// Best effort cleanup for a newly-stored secret not linked to the provider row.
		if derr := coffer.DeleteCredentialsUnlessFK(ctx, coffer.ProviderCredentialsNamespace, credID); derr != nil {
			if span := trace.SpanFromContext(ctx); span != nil {
				span.AddEvent("coffer.StoreCredentials.cleanup_error", trace.WithAttributes(
					attribute.String("error", derr.Error()),
					attribute.String("provider_id", id.String()),
					attribute.String("new_cred_id", credID.String()),
				))
			}
		}

		if errors.Is(err, errors.ErrCASFailed) {
			return api.Error(http.StatusConflict, err, "could not update provider, changes conflict with an existing provider")
		}
		return s.ReplyStoreError(err, "provider")
	}

	// Best effort old-secret cleanup after the provider row has been updated.
	if oldCredID.Valid && oldCredID.ULID != credID {
		if err = coffer.DeleteCredentialsUnlessFK(ctx, coffer.ProviderCredentialsNamespace, oldCredID.ULID); err != nil {
			if span := trace.SpanFromContext(ctx); span != nil {
				span.AddEvent("coffer.DeleteCredentialsUnlessFK.error", trace.WithAttributes(
					attribute.String("error", err.Error()),
					attribute.String("provider_id", id.String()),
					attribute.String("old_cred_id", oldCredID.ULID.String()),
					attribute.String("new_cred_id", credID.String()),
				))
			}
		}
	}

	c.JSON(http.StatusOK, api.NewProvider(provider))
	return nil
}
