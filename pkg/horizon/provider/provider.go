package provider

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/auth"   // TODO: cannot import this from endeavor
	"go.rtnl.ai/endeavor/pkg/coffer" // TODO: cannot import this from endeavor
	"go.rtnl.ai/endeavor/pkg/errors" // TODO: cannot import this from endeavor
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/openai"
	"go.rtnl.ai/endeavor/pkg/horizon/openrouter"
	"go.rtnl.ai/endeavor/pkg/store"        // TODO: cannot import this from endeavor
	"go.rtnl.ai/endeavor/pkg/store/models" // TODO: cannot import this from endeavor
)

// --- Client Interfaces ---

type InferenceClient interface {
	Generate(ctx context.Context, req *horizon.Request) (*horizon.Response, error)
}

type CatalogClient interface {
	FetchCatalog(ctx context.Context) ([]models.Model, error)
}

// --- Provider Client Implementation ---

type ProviderClient struct {
	provider  *models.Provider
	inference InferenceClient
	catalog   CatalogClient
}

// FIXME: remove all the external crap here, take just a config and maybe an http client and other options (use an Options here for this, so we can add more later easily)
func New(ctx context.Context, provider *models.Provider, credential *models.ProviderCredential) (out *ProviderClient, err error) {
	if provider == nil {
		return nil, errors.ErrProviderRequired
	}

	var store *store.Store

	defer func() {
		if derr := store.UpdateProviderStatus(ctx, provider.ID, provider.Status); derr != nil && err == nil {
			// Only set the New() call error if only this defer call failed, otherwise do a best-effort status update.
			err = derr
		}
	}()

	provider.Status = enum.StatusInitializing

	var creds *auth.Credentials
	if creds, err = coffer.RetrieveCredentials(ctx, coffer.ProviderCredentialsNamespace, credential.SecretID); err != nil {
		provider.Status = enum.StatusError
		return nil, err
	}

	inference, err := NewInferenceClient(provider, creds)
	if err != nil {
		provider.Status = enum.StatusError
		return nil, err
	}

	catalog, err := NewCatalogClient(provider, creds)
	if err != nil {
		provider.Status = enum.StatusError
		return nil, err
	}

	out = &ProviderClient{
		provider:  provider,
		inference: inference,
		catalog:   catalog,
	}

	if err = out.CheckConnectivity(ctx); err != nil {
		provider.Status = enum.StatusError
		return nil, err
	}

	provider.Status = enum.StatusConnected
	return out, nil
}

func (p *ProviderClient) Generate(ctx context.Context, req *horizon.Request) (*horizon.Response, error) {
	if p == nil || p.inference == nil {
		return nil, errors.ErrInferenceRequired
	}
	return p.inference.Generate(ctx, req)
}

func (p *ProviderClient) FetchCatalog(ctx context.Context) ([]models.Model, error) {
	if p == nil || p.catalog == nil {
		return nil, errors.ErrCatalogRequired
	}
	return p.catalog.FetchCatalog(ctx)
}

func (p *ProviderClient) CheckConnectivity(_ context.Context) error {
	// TODO: run basic inference and catalog connectivity checks and update the provider status in the database
	return nil
}

// Returns a new [InferenceClient] for the given provider and credentials. Uses
// [models.Provider.APIType] to determine the appropriate client implementation.
func NewInferenceClient(provider *models.Provider, creds *auth.Credentials) (InferenceClient, error) {
	conf := client.Config{
		ID:                provider.ID,
		Name:              provider.Name,
		InferenceEndpoint: provider.Endpoint,
		Credentials:       creds,
	}

	switch provider.APIType {
	case enum.APITypeMock:
		return NewMockInferenceClient(), nil
	case enum.APITypeOpenAIChatCompletions:
		return openai.NewChatCompletions(conf)
	case enum.APITypeOpenAIResponses:
		return openai.NewResponses(conf)
	default:
		return nil, errors.ErrUnsupportedAPIType
	}
}

// Returns a new [CatalogClient] for the given provider and credentials. Uses
// [models.Provider.ProviderType] to determine the appropriate client implementation.
func NewCatalogClient(provider *models.Provider, creds *client.Credentials) (CatalogClient, error) {
	switch provider.ProviderType {
	case enum.ProviderTypeMock:
		return NewMockCatalogClient(), nil
	case enum.ProviderTypeOpenRouter:
		return openrouter.NewCatalogClient(provider.CatalogURL, creds)
	case enum.ProviderTypeOpenAI, enum.ProviderTypeOpenAICompatible:
		return openai.NewCatalogClient(provider.CatalogURL, creds)
	default:
		return nil, errors.ErrUnsupportedProviderType
	}
}
