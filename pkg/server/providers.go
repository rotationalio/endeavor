package server

// JSON-only APIv2 provider routes and handlers.

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/catalog"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/endeavor/pkg/web"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

//=============================================================================
// Provider Handlers
//=============================================================================

// ListProviders returns a paginated list of providers.
func (s *Server) ListProviders(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err       error
		in        *api.ProviderListQuery
		providers []*models.Provider
	)

	in = &api.ProviderListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider list query")
	}

	if providers, err = s.store.ListProviders(ctx, in.Filter(DefaultListOrder)); err != nil {
		return s.ReplyStoreError(err, resource.Provider)
	}

	out := api.NewProviderList(providers, &in.PageQuery)
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "workspace/governance/partials/providers/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

// ensureProviderTypeAvailable checks the endpoint-level cardinality rule
// before credentials are stored, preventing rejected creates from leaving an
// orphaned secret behind.
func (s *Server) ensureProviderTypeAvailable(ctx context.Context, providerType types.ProviderType) *errors.HTTPError {
	if !providerType.IsSingleInstance() {
		return nil
	}

	providers, err := s.store.ListProviders(ctx, filter.Where("provider_type", filter.Eq, providerType))
	if err != nil {
		return s.ReplyStoreError(err, resource.Provider)
	}
	if len(providers) > 0 {
		return api.Error(
			http.StatusUnprocessableEntity,
			errors.ErrProviderTypeAlreadyExists,
			providerType.DisplayName()+" allows only one provider; add another credential to the existing provider instead",
		)
	}
	return nil
}

// CreateProvider creates a new provider, including a credential.
func (s *Server) CreateProvider(ctx context.Context, c *gin.Context) *errors.HTTPError {
	var (
		err        error
		in         *api.ProviderCreateForm
		provider   *models.Provider
		credential *models.ProviderCredential
		secretID   ulid.ULID
	)

	in = &api.ProviderCreateForm{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate provider data")
	}

	if provider, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process provider data")
	}

	if herr := s.ensureProviderTypeAvailable(ctx, provider.ProviderType); herr != nil {
		return herr
	}

	if secretID, err = credentials.Store(ctx, coffer.ProviderCredentialsNamespace, in.Credential.Credentials); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not store provider credentials")
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		if provider.ProviderType.IsSingleInstance() {
			cursor, cerr := tx.ListProviders(filter.Where("provider_type", filter.Eq, provider.ProviderType))
			if cerr != nil {
				return cerr
			}
			existing, cerr := cursor.List()
			cursor.CloseRows()
			if cerr != nil {
				return cerr
			}
			if len(existing) > 0 {
				return errors.ErrProviderTypeAlreadyExists
			}
		}

		isDefault := provider.IsDefault
		provider.IsDefault = false

		if _, err = tx.CreateProvider(provider); err != nil {
			return err
		}

		credential = in.Credential.Model(provider.ID, secretID)
		credential.IsDefault = true // For a new provider, the first credential is the default.

		if _, err = tx.CreateProviderCredential(credential); err != nil {
			return err
		}

		if isDefault {
			if err = tx.SetDefaultProvider(provider.ID); err != nil {
				return err
			}
			provider.IsDefault = true
		}

		return nil
	}); err != nil {
		if derr := credentials.DeleteUnlessFK(ctx, coffer.ProviderCredentialsNamespace, secretID); derr != nil {
			s.addCredCleanupEvent(ctx, "DeleteCredentialsUnlessFK", provider.ID, secretID, derr)
		}

		if errors.Is(err, errors.ErrProviderTypeAlreadyExists) {
			return api.Error(
				http.StatusUnprocessableEntity,
				errors.ErrProviderTypeAlreadyExists,
				provider.ProviderType.DisplayName()+" allows only one provider; add another credential to the existing provider instead",
			)
		}

		return s.ReplyStoreError(err, resource.Provider)
	}

	if err = catalog.EnqueueProviderSync(ctx, provider.ID); err != nil {
		// Only log/trace the error; the catalog sync task will be retried
		// automatically on the next cycle
		rlog.WarnAttrs(ctx, "could not queue provider catalog sync task after creating the provider",
			slog.Any("err", err),
			slog.String("provider_id", provider.ID.String()),
		)
		teltrace.AddSpanEvent(ctx, "api.provider_catalog_sync.queue_failed",
			attrs.ULID(resource.Provider, provider.ID),
			attrs.String("api.operation", "createProvider"),
		)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerCreateEvent(c, resource.Provider)
	}

	c.JSON(http.StatusCreated, api.NewProvider(provider))
	return nil
}

const (
	providerDetailTemplate = "workspace/providers/partials/single.html"
	providerEditTemplate   = "workspace/providers/partials/edit.html"
	providerDeleteTemplate = "components/modals/delete.html"
)

// RetrieveProvider returns a single provider by ID.
func (s *Server) RetrieveProvider(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err      error
			id       any
			provider *models.Provider
			out      *api.Provider
		)

		if id, herr = ParseIdentifier(c, "id"); herr != nil {
			return herr
		}

		if provider, err = s.store.RetrieveProvider(ctx, id); err != nil {
			return s.ReplyStoreError(err, resource.Provider)
		}

		out = api.NewProvider(provider)

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithResource(resource.Provider, out.Name, out.URL(true)).WithAPIData(out),
		})
		return nil
	}
}

// UpdateProvider updates an existing provider.
func (s *Server) UpdateProvider(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err      error
		id       any
		in       *api.Provider
		provider *models.Provider
		current  *models.Provider
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	in = &api.Provider{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider data")
	}

	if verr := in.Validate(c.Request.Method); verr != nil {
		if errList, ok := verr.(errors.ValidationErrors); ok {
			err = errors.ValidationError(err, errList...)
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

	provider.SetIdentifier(id)
	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		if current, err = tx.RetrieveProvider(id); err != nil {
			return err
		}
		provider.UsageID = current.UsageID
		if provider.IsDefault {
			if err = tx.SetDefaultProvider(id); err != nil {
				return err
			}
		}
		return tx.UpdateProvider(provider)
	}); err != nil {
		return s.ReplyStoreError(err, resource.Provider)
	}

	if htmx.IsHTMXRequest(c) {
		if htmx.RedirectOnSlugChange(c, current.Slug, provider.Slug, "/providers/"+provider.Slug) {
			return nil
		}
		htmx.TriggerUpdateEvent(c, resource.Provider)
	}

	c.JSON(http.StatusOK, api.NewProvider(provider))
	return nil
}

// PatchProvider partially updates an existing provider.
func (s *Server) PatchProvider(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err      error
		id       any
		in       *api.ProviderPatch
		provider *models.Provider
		oldSlug  string
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	in = &api.ProviderPatch{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider data")
	}
	if err = in.Validate(); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate provider data")
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		if provider, err = tx.RetrieveProvider(id); err != nil {
			return err
		}
		oldSlug = provider.Slug

		in.Merge(provider)

		if in.IsDefault != nil && *in.IsDefault {
			if err = tx.SetDefaultProvider(id); err != nil {
				return err
			}
			provider.IsDefault = true
		}

		return tx.UpdateProvider(provider)
	}); err != nil {
		return s.ReplyStoreError(err, resource.Provider)
	}

	if htmx.IsHTMXRequest(c) {
		if htmx.RedirectOnSlugChange(c, oldSlug, provider.Slug, "/providers/"+provider.Slug) {
			return nil
		}
		htmx.TriggerUpdateEvent(c, resource.Provider)
	}

	c.JSON(http.StatusOK, api.NewProvider(provider))
	return nil
}

// RetrieveDefaultProvider returns the global default provider.
func (s *Server) RetrieveDefaultProvider(ctx context.Context, c *gin.Context) *errors.HTTPError {
	provider, err := s.store.RetrieveDefaultProvider(ctx)
	if errors.Is(err, errors.ErrNoDefaultProvider) {
		return api.Error(http.StatusNotFound, err, "no default provider")
	}
	if err != nil {
		return s.ReplyStoreError(err, resource.Provider)
	}

	c.JSON(http.StatusOK, api.NewProvider(provider))
	return nil
}

// UpdateProviderStatus updates the [types.Status] of a provider. Use the status
// name strings from [types.StatusNames] as the status parameter.
func (s *Server) UpdateProviderStatus(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		id         any
		providerID ulid.ULID
		st         string
		status     types.Status
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if st = c.Param("status"); st == "" {
		return api.Error(http.StatusBadRequest, nil, "could not parse provider status")
	}
	if status, err = types.ParseStatus(st); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider status")
	}

	if err = s.store.UpdateProviderStatus(ctx, id, status); err != nil {
		return s.ReplyStoreError(err, resource.Provider)
	}

	// Enabling a provider sets pending and queues an immediate catalog sync so
	// status can advance to connected without waiting for the next controller cycle.
	if status == types.StatusPending {
		if providerID, err = s.store.ProviderExists(ctx, id); err != nil {
			return s.ReplyStoreError(err, resource.Provider)
		}
		if err = catalog.EnqueueProviderSync(ctx, providerID); err != nil {
			rlog.WarnAttrs(ctx, "could not queue provider catalog sync task after enabling the provider",
				slog.Any("err", err),
				slog.String("provider_id", providerID.String()),
			)
			teltrace.AddSpanEvent(ctx, "api.provider_catalog_sync.queue_failed",
				attrs.ULID(resource.Provider, providerID),
				attrs.String("api.operation", "updateProviderStatus"),
			)
		}
	}

	// Wake the detail-page status poller so the badge and actions update without a reload.
	if htmx.IsHTMXRequest(c) {
		c.Header(htmx.HXTrigger, "provider-refresh-started")
	}

	c.Status(http.StatusNoContent)
	return nil
}

// DeleteProvider deletes a provider by ID.
func (s *Server) DeleteProvider(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  any
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.DeleteProvider(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Provider)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerDeleteEvent(c, resource.Provider)
	}

	c.Status(http.StatusNoContent)
	return nil
}

//=============================================================================
// Provider Connectivity Handlers
//=============================================================================

// TestProviderConnectivity tests the connectivity of a provider using its default credential.
func (s *Server) TestProviderConnectivity(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		id           any
		provider     *models.Provider
		providerCred *models.ProviderCredential
		creds        *credentials.Credentials
		result       api.ProviderStatusResponse
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if provider, err = s.store.RetrieveProvider(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Provider)
	}

	if providerCred, err = s.store.RetrieveDefaultProviderCredential(ctx, provider.ID); err != nil {
		if errors.Is(err, errors.ErrNoDefaultProviderCredential) {
			return api.Error(http.StatusNotFound, err, "no default provider credential")
		}
		return s.ReplyStoreError(err, resource.ProviderCredential)
	}

	if creds, err = credentials.Load(ctx, coffer.ProviderCredentialsNamespace, providerCred.SecretID); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not load provider credentials")
	}

	conf := config.Provider{
		ID:                provider.ID,
		APIType:           provider.APIType,
		InferenceEndpoint: provider.Endpoint,
		ProviderType:      provider.ProviderType,
		CatalogEndpoint:   provider.CatalogURL,
		Credentials:       creds,
	}

	if result, herr = s.checkProviderConnectivity(ctx, provider, providerCred, conf, true); herr != nil {
		return herr
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     result,
		HTMLName: "workspace/governance/partials/providers/test_connectivity.html",
		HTMLData: scene.New(c).WithAPIData(result),
	})
	return nil
}

// RefreshProviderCatalog queues a provider catalog sync into the model registry.
func (s *Server) RefreshProviderCatalog(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  any
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	providerID, err := s.store.ProviderExists(ctx, id)
	if err != nil {
		return s.ReplyStoreError(err, resource.Provider)
	}
	if providerID.IsZero() {
		return api.Error(http.StatusNotFound, errors.ErrNotFound, "provider not found")
	}

	// Mark pending so the detail-page poller runs until sync finishes.
	if err = s.store.UpdateProviderStatus(ctx, providerID, types.StatusPending); err != nil {
		return s.ReplyStoreError(err, resource.Provider)
	}

	if err = catalog.EnqueueProviderSync(ctx, providerID); err != nil {
		rlog.WarnAttrs(ctx, "could not queue provider catalog sync task manually",
			slog.Any("err", err),
			slog.String("provider_id", providerID.String()),
		)
		teltrace.AddSpanEvent(ctx, "api.provider_catalog_sync.queue_failed",
			attrs.ULID(resource.Provider, providerID),
			attrs.String("api.operation", "refreshProviderCatalog"),
		)
		return api.Error(http.StatusInternalServerError, err, "could not sync provider catalog")
	}

	// Wake the existing status poller immediately while the sync runs asynchronously.
	if htmx.IsHTMXRequest(c) {
		c.Header(htmx.HXTrigger, "provider-refresh-started")
		c.JSON(http.StatusNoContent, nil)
		return nil
	}

	c.JSON(http.StatusOK, nil)
	return nil
}

// ProviderStatus renders the lightweight HTMX-only status fragment for a
// provider. While the provider is pending or initializing the response is 200
// so hx-trigger="every …" keeps polling. Any other status returns 286
// (htmx.StatusCancelPolling) to stop polling per the HTMX docs.
func (s *Server) ProviderStatus(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		id       any
		err      error
		provider *models.Provider
		out      *api.Provider
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if provider, err = s.store.RetrieveProvider(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Provider)
	}

	out = api.NewProvider(provider)
	statusCode := http.StatusOK
	if !providerStatusIsPolling(out.Status) {
		statusCode = htmx.StatusCancelPolling
		// Reload the model catalog once polling ends on a successful sync.
		if out.Status == types.StatusConnected {
			c.Header(htmx.HXTrigger, "provider-synced")
		}
	}

	c.HTML(statusCode, "workspace/providers/components/status.html", scene.New(c).WithAPIData(out))
	return nil
}

// providerStatusIsPolling reports whether the status poller should keep
// issuing requests for this provider status.
func providerStatusIsPolling(status types.Status) bool {
	switch status {
	case types.StatusUnknown, types.StatusPending, types.StatusInitializing:
		return true
	default:
		return false
	}
}

// TestProviderCredentialConnectivity tests the connectivity of a specific provider credential.
func (s *Server) TestProviderCredentialConnectivity(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		id           any
		provider     *models.Provider
		providerCred *models.ProviderCredential
		creds        *credentials.Credentials
		result       api.ProviderStatusResponse
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if provider, err = s.store.RetrieveProvider(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Provider)
	}

	secretParam := c.Param("secret_id")
	if secretParam == "" {
		return api.Error(http.StatusBadRequest, errors.ErrNotFound, "provider credential secret ID is required")
	}
	var secretID ulid.ULID
	if secretID, err = ulid.Parse(secretParam); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider credential secret ID")
	}
	if providerCred, err = s.store.RetrieveProviderCredential(ctx, provider.ID, secretID); err != nil {
		return s.ReplyStoreError(err, resource.ProviderCredential)
	}

	if creds, err = credentials.Load(ctx, coffer.ProviderCredentialsNamespace, providerCred.SecretID); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not load provider credentials")
	}

	conf := config.Provider{
		ID:                provider.ID,
		APIType:           provider.APIType,
		InferenceEndpoint: provider.Endpoint,
		ProviderType:      provider.ProviderType,
		CatalogEndpoint:   provider.CatalogURL,
		Credentials:       creds,
	}

	if result, herr = s.checkProviderConnectivity(ctx, provider, providerCred, conf, true); herr != nil {
		return herr
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     result,
		HTMLName: "workspace/governance/partials/providers/test_connectivity.html",
		HTMLData: scene.New(c).WithAPIData(result),
	})
	return nil
}

// TestProviderFormConnectivity tests connectivity using a provider create form without persisting.
func (s *Server) TestProviderFormConnectivity(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		in           *api.ProviderCreateForm
		provider     *models.Provider
		providerCred *models.ProviderCredential
		result       api.ProviderStatusResponse
	)

	in = &api.ProviderCreateForm{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate provider data")
	}

	if provider, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process provider data")
	}

	providerCred = in.Credential.Model(ulid.Zero, ulid.Zero)

	conf := config.Provider{
		ID:                ulid.MakeSecure(),
		NoCache:           true, // Do not cache the provider client for the temporary provider.
		APIType:           provider.APIType,
		InferenceEndpoint: provider.Endpoint,
		ProviderType:      provider.ProviderType,
		CatalogEndpoint:   provider.CatalogURL,
		Credentials:       in.Credential.Credentials,
	}

	if result, herr = s.checkProviderConnectivity(ctx, provider, providerCred, conf, false); herr != nil {
		return herr
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     result,
		HTMLName: "workspace/governance/partials/providers/test_connectivity.html",
		HTMLData: scene.New(c).WithAPIData(result),
	})
	return nil
}

// checkProviderConnectivity runs catalog and inference checks for the given provider
// and credential. When updateStatus is true, persisted provider and credential status
// values are updated when they differ from the check result.
func (s *Server) checkProviderConnectivity(
	ctx context.Context,
	provider *models.Provider,
	providerCred *models.ProviderCredential,
	conf config.Provider,
	updateStatus bool,
) (api.ProviderStatusResponse, *errors.HTTPError) {
	providerClient, err := client.NewProvider(conf)
	if err != nil {
		return api.ProviderStatusResponse{}, api.Error(http.StatusInternalServerError, err, "could not create provider client")
	}

	status, serr := providerClient.CheckConnectivity(ctx)

	if updateStatus {
		if provider.Status != status {
			if err = s.store.UpdateProviderStatus(ctx, provider.ID, status); err != nil {
				return api.ProviderStatusResponse{}, s.ReplyStoreError(err, resource.Provider)
			}
		}

		if providerCred.Status != status {
			if err = s.store.UpdateProviderCredentialStatus(ctx, provider.ID, providerCred.SecretID, status); err != nil {
				return api.ProviderStatusResponse{}, s.ReplyStoreError(err, resource.ProviderCredential)
			}
		}
	}

	return api.NewProviderStatusResponse(status, serr), nil
}

//=============================================================================
// Provider Model Handlers
//=============================================================================

// ListProviderModels returns models for a provider. Does not return restricted
// models unless explicitly requested.
func (s *Server) ListProviderModels(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		slugOrID any
		id       ulid.ULID
		models   *api.ModelList
		query    *api.ModelListQuery
		err      error
	)

	if slugOrID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if id, err = s.store.ProviderExists(ctx, slugOrID); err != nil {
		if errors.Is(herr, errors.ErrNotFound) {
			return api.Error(http.StatusNotFound, herr, "provider not found")
		}
		return s.ReplyStoreError(herr, resource.Provider)
	}

	query = &api.ModelListQuery{}
	if err = c.BindQuery(query); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse model list query")
	}
	query.ProviderID = id

	if models, herr = s.fetchModelList(ctx, query); herr != nil {
		return herr
	}

	htmlData := scene.New(c).WithAPIData(models)
	htmlData["ProviderID"] = id

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     models,
		HTMLName: "workspace/providers/partials/model-catalog/list.html",
		HTMLData: htmlData,
	})
	return nil
}

//=============================================================================
// Provider Credential Handlers
//=============================================================================

// ListProviderCredentials returns credentials for a provider.
func (s *Server) ListProviderCredentials(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		id         any
		providerID ulid.ULID
		in         *api.ProviderCredentialListQuery
		list       []*models.ProviderCredential
		listError  bool
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	in = &api.ProviderCredentialListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider credential list query")
	}

	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		if providerID, err = tx.ProviderExists(id); err != nil {
			return err
		}

		if providerID.IsZero() {
			return errors.ErrNotFound
		}

		cursor, cerr := tx.ListProviderCredentials(in.Filter(DefaultListOrder).And("provider_id", filter.Eq, id))
		if cerr != nil {
			listError = true
			return cerr
		}
		defer cursor.CloseRows()

		if list, cerr = cursor.List(); cerr != nil {
			listError = true
			return cerr
		}
		return nil
	}); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return api.Error(http.StatusNotFound, errors.ErrNotFound, "provider not found")
		}
		if listError {
			return s.ReplyStoreError(err, resource.ProviderCredential)
		}
		return s.ReplyStoreError(err, resource.Provider)
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     api.NewProviderCredentialList(list, &in.PageQuery),
		HTMLName: "workspace/providers/partials/credentials/list.html",
		HTMLData: scene.New(c).WithAPIData(api.NewProviderCredentialList(list, &in.PageQuery)),
	})

	return nil
}

// CreateProviderCredential creates credentials for a provider.
func (s *Server) CreateProviderCredential(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err              error
		ulidOrSlug       any
		in               *api.ProviderCredentialCreateForm
		row              *models.ProviderCredential
		secretID         ulid.ULID
		providerID       ulid.ULID
		shouldSetDefault bool
	)

	if ulidOrSlug, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	in = &api.ProviderCredentialCreateForm{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider credential data")
	}
	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate provider credential data")
	}

	if secretID, err = credentials.Store(ctx, coffer.ProviderCredentialsNamespace, in.Credentials); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not store provider credentials")
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		if providerID, err = tx.ProviderExists(ulidOrSlug); err != nil {
			return err
		} else if providerID.IsZero() {
			return errors.ErrNotFound
		}

		row = in.Model(providerID, secretID)
		shouldSetDefault = row.IsDefault
		if shouldSetDefault {
			// Insert first, then promote to default to satisfy unique-default constraint.
			row.IsDefault = false
		}

		_, err = tx.CreateProviderCredential(row)
		if err != nil {
			return err
		}

		if shouldSetDefault {
			return tx.SetDefaultProviderCredential(providerID, secretID)
		}

		return err
	}); err != nil {
		if derr := credentials.DeleteUnlessFK(ctx, coffer.ProviderCredentialsNamespace, secretID); derr != nil {
			s.addCredCleanupEvent(ctx, "DeleteCredentialsUnlessFK", providerID, secretID, derr)
		}

		if errors.Is(err, errors.ErrNotFound) {
			return api.Error(http.StatusNotFound, errors.ErrNotFound, "provider not found")
		}
		return s.ReplyStoreError(err, resource.ProviderCredential)
	}

	if shouldSetDefault {
		row.IsDefault = true
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerCreateEvent(c, resource.ProviderCredential)
	}

	c.JSON(http.StatusCreated, api.NewProviderCredential(row))
	return nil
}

const (
	providerCredentialDeleteTemplate = "components/modals/delete.html"
)

// RetrieveProviderCredential returns a single provider credential by ID.
func (s *Server) RetrieveProviderCredential(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err        error
			providerID ulid.ULID
			secretID   ulid.ULID
			credential *models.ProviderCredential
			out        *api.ProviderCredential
		)

		if providerID, herr = ParseULID(c, "id"); herr != nil {
			return herr
		}
		if secretID, herr = ParseULID(c, "secret_id"); herr != nil {
			return herr
		}

		if credential, err = s.store.RetrieveProviderCredential(ctx, providerID, secretID); err != nil {
			return s.ReplyStoreError(err, resource.ProviderCredential)
		}

		out = api.NewProviderCredential(credential)

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithResource(resource.ProviderCredential, out.Name, out.URL(true)).WithAPIData(out),
		})
		return nil
	}
}

// UpdateProviderCredential updates mutable metadata for a provider credential (PUT).
func (s *Server) UpdateProviderCredential(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		id         any
		secretID   ulid.ULID
		providerID ulid.ULID
		in         *api.ProviderCredentialUpdate
		current    *models.ProviderCredential
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}
	if secretID, herr = ParseULID(c, "secret_id"); herr != nil {
		return herr
	}

	in = &api.ProviderCredentialUpdate{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider credential data")
	}
	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate provider credential data")
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		if providerID, err = tx.ProviderExists(id); err != nil {
			return err
		} else if providerID.IsZero() {
			return errors.ErrNotFound
		}

		if current, err = tx.RetrieveProviderCredential(providerID, secretID); err != nil {
			return err
		}

		in.Apply(current)

		if in.IsDefault {
			if err = tx.SetDefaultProviderCredential(providerID, secretID); err != nil {
				return err
			}
			current.IsDefault = true
		}

		return tx.UpdateProviderCredential(current)
	}); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return api.Error(http.StatusNotFound, errors.ErrNotFound, "provider not found")
		}
		return s.ReplyStoreError(err, resource.ProviderCredential)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerUpdateEvent(c, resource.ProviderCredential)
	}

	c.JSON(http.StatusOK, api.NewProviderCredential(current))
	return nil
}

// PatchProviderCredential partially updates mutable metadata for a provider credential.
func (s *Server) PatchProviderCredential(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		id         any
		secretID   ulid.ULID
		providerID ulid.ULID
		in         *api.ProviderCredentialPatch
		current    *models.ProviderCredential
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}
	if secretID, herr = ParseULID(c, "secret_id"); herr != nil {
		return herr
	}

	in = &api.ProviderCredentialPatch{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse provider credential data")
	}
	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate provider credential data")
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		if providerID, err = tx.ProviderExists(id); err != nil {
			return err
		} else if providerID.IsZero() {
			return errors.ErrNotFound
		}

		if current, err = tx.RetrieveProviderCredential(providerID, secretID); err != nil {
			return err
		}

		in.Merge(current)

		if in.IsDefault != nil && *in.IsDefault {
			if err = tx.SetDefaultProviderCredential(providerID, secretID); err != nil {
				return err
			}
			current.IsDefault = true
		}

		return tx.UpdateProviderCredential(current)
	}); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return api.Error(http.StatusNotFound, errors.ErrNotFound, "provider not found")
		}
		return s.ReplyStoreError(err, resource.ProviderCredential)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerUpdateEvent(c, resource.ProviderCredential)
	}

	c.JSON(http.StatusOK, api.NewProviderCredential(current))
	return nil
}

// RetrieveDefaultProviderCredential returns the default credential for a provider.
func (s *Server) RetrieveDefaultProviderCredential(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		id         any
		providerID ulid.ULID
		credential *models.ProviderCredential
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if providerID, err = s.store.ProviderExists(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Provider)
	}
	if providerID.IsZero() {
		return api.Error(http.StatusNotFound, errors.ErrNotFound, "provider not found")
	}

	if credential, err = s.store.RetrieveDefaultProviderCredential(ctx, providerID); err != nil {
		if errors.Is(err, errors.ErrNoDefaultProviderCredential) {
			return api.Error(http.StatusNotFound, err, "no default provider credential")
		}
		return s.ReplyStoreError(err, resource.ProviderCredential)
	}

	c.JSON(http.StatusOK, api.NewProviderCredential(credential))
	return nil
}

// DeleteProviderCredential deletes a provider credential.
func (s *Server) DeleteProviderCredential(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err        error
		id         any
		providerID ulid.ULID
		secretID   ulid.ULID
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}
	if secretID, herr = ParseULID(c, "secret_id"); herr != nil {
		return herr
	}

	if err = s.store.WithTx(ctx, nil, func(tx *store.Txn) error {
		if providerID, err = tx.ProviderExists(id); err != nil {
			return err
		} else if providerID.IsZero() {
			return errors.ErrNotFound
		}

		if _, err = tx.RetrieveProviderCredential(providerID, secretID); err != nil {
			return err
		}
		_, err = tx.DeleteProviderCredential(providerID, secretID)
		return err
	}); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return api.Error(http.StatusNotFound, errors.ErrNotFound, "provider not found")
		}
		return s.ReplyStoreError(err, resource.ProviderCredential)
	}

	if err = credentials.DeleteUnlessFK(ctx, coffer.ProviderCredentialsNamespace, secretID); err != nil {
		s.addCredCleanupEvent(ctx, "DeleteCredentialsUnlessFK", providerID, secretID, err)
	}

	if htmx.IsHTMXRequest(c) {
		htmx.TriggerDeleteEvent(c, resource.ProviderCredential)
	}

	c.Status(http.StatusNoContent)
	return nil
}

// addCredCleanupEvent adds a trace event for coffer cleanup failures.
// TODO: when we have support in purser/coffer to set a secret in a user
// provided transaction, we can remove all of the cred cleanup code because it
// will fail along with the transaction (this is the only comment for this TODO;
// this function is called from the handlers that require cred cleanup due to
// attempting our best to synchronize cred cleanup with the transaction, even if
// that is flaky with the current pattern).
func (s *Server) addCredCleanupEvent(ctx context.Context, event string, providerID, secretID ulid.ULID, err error) {
	if span := trace.SpanFromContext(ctx); span != nil {
		span.AddEvent(event, trace.WithAttributes(
			attribute.String("error", err.Error()),
			attribute.String("provider_id", providerID.String()),
			attribute.String("secret_id", secretID.String()),
		))
	}
}

//=============================================================================
// Provider Types
//=============================================================================

const (
	listProviderTypesTemplate = "workspace/governance/forms/add_provider.html"
)

// Returns the static provider-type select options.
//
// NOTE: the handler func is initialized when the route is created and that is when the
// HTMX template is rendered. The rendered template is essentially cached into memory
// and returned as fast as possible.
//
// NOTE: if the template is incorrect then this method will panic when routes are created.
func (s *Server) ListProviderTypes() HandlerFunc {
	// Initialize the providerSelectList once and cache it in memory on the stack.
	// NOTE: no other variables are allocated on the stack for memory safety.
	cached := s.CacheTemplate(
		listProviderTypesTemplate,
		scene.New(nil).WithAPIData(api.NewProviderSelectList()),
	)

	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		// Write the cached template into the response body.
		c.DataFromReader(http.StatusOK, cached.ContentLength(), cached.ContentType(), cached.Reader(), nil)
		return nil
	}
}

const (
	providerTypeDefaultsTemplate = "workspace/governance/partials/providers/input.html"
)

// Returns a single [api.ProviderDefaultOptions] for a provider type.
// HTMX Only Endpoint - no API documentation required.
//
// NOTE: the handler func is initialized when the route is created and that is when the
// HTMX template is rendered. The rendered template is essentially cached into memory
// and returned as fast as possible.
//
// NOTE: if the template is incorrect then this method will panic when routes are created.
func (s *Server) RetrieveProviderTypeDefaults() HandlerFunc {
	// Create a cache map for the default options for each provider type.
	cached := make(
		map[types.ProviderType]*web.CachedResponse,
		len(api.AvailableProviderTypes),
	)

	// Generate the rendered templates for each provider type.
	for _, availableType := range api.AvailableProviderTypes {
		cached[availableType] = s.CacheTemplate(
			providerTypeDefaultsTemplate,
			scene.New(nil).WithAPIData(api.DefaultProviderOptions(availableType)),
		)
	}

	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			ok           bool
			err          error
			providerType types.ProviderType
			defaults     *web.CachedResponse
		)

		if providerType, err = types.ParseProviderType(c.Param("type")); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse provider type")
		}

		if defaults, ok = cached[providerType]; !ok {
			return api.Error(http.StatusNotFound, errors.ErrNotFound, "provider type not found")
		}

		c.DataFromReader(http.StatusOK, defaults.ContentLength(), defaults.ContentType(), defaults.Reader(), nil)
		return nil
	}
}
