package client

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/cache"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/catalog"
	"go.rtnl.ai/endeavor/pkg/horizon/catalog/governance"
	"go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/horizon/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/mock"
	"go.rtnl.ai/endeavor/pkg/horizon/openai"
	"go.rtnl.ai/endeavor/pkg/horizon/openrouter"
	"go.rtnl.ai/endeavor/pkg/horizon/params"
)

//===============================================
// Interfaces
//===============================================

// Inference is the inference surface for a provider client.
type Inference interface {
	Generate(ctx context.Context, req *horizon.Request) (*horizon.Response, error)
}

// Catalog is the catalog surface for a provider client.
type Catalog interface {
	// Fetch returns a list of models from the provider catalog, restricted by
	// the included governance policies.
	Fetch(ctx context.Context, policies ...governance.Policy) ([]catalog.Model, error)

	// Retrieve returns a model from the provider catalog by model ID (ID may
	// differ from provider to provider), restricted by the included governance
	// policies.
	Retrieve(ctx context.Context, modelID string, policies ...governance.Policy) (*catalog.Model, error)
}

//===============================================
// Provider
//===============================================

// Provider is a Horizon provider client composed of inference and catalog backends.
type Provider struct {
	conf      config.Provider
	inference Inference
	catalog   Catalog
}

//===============================================
// Constructor
//===============================================

// A cache of [Provider] clients by [config.Provider].
var providerCache = &cache.SafeMap[config.Provider, *Provider]{}

// Returns a [Provider] client for the given configuration. Clients are cached
// by [config.Provider] to avoid creating multiple clients for the same
// configuration.
func NewProvider(conf config.Provider) (*Provider, error) {
	return providerCache.GetOrCreate(conf, func(c config.Provider) (*Provider, error) {
		return newProvider(c)
	})
}

func newProvider(conf config.Provider) (p *Provider, err error) {
	if err = conf.Validate(); err != nil {
		return nil, err
	}

	p = &Provider{conf: conf}

	if p.inference, err = newInference(conf); err != nil {
		return nil, err
	}

	if p.catalog, err = newCatalog(conf); err != nil {
		return nil, err
	}

	return p, nil
}

//=============================================================================
// API Methods
//=============================================================================

// Generate executes an inference request.
func (p *Provider) Generate(ctx context.Context, req *horizon.Request) (*horizon.Response, error) {
	if p == nil || p.inference == nil {
		return nil, errors.ErrInferenceRequired
	}
	return p.inference.Generate(ctx, req)
}

// FetchCatalog returns models from the provider catalog.
func (p *Provider) FetchCatalog(ctx context.Context, policies ...governance.Policy) ([]catalog.Model, error) {
	if p == nil || p.catalog == nil {
		return nil, errors.ErrCatalogRequired
	}
	return p.catalog.Fetch(ctx, policies...)
}

// RetrieveModel retrieves a model from the provider catalog.
func (p *Provider) RetrieveModel(ctx context.Context, modelID string, policies ...governance.Policy) (*catalog.Model, error) {
	if p == nil || p.catalog == nil {
		return nil, errors.ErrCatalogRequired
	}
	return p.catalog.Retrieve(ctx, modelID, policies...)
}

//=============================================================================
// Connectivity
//=============================================================================

// CheckConnectivity runs basic inference and catalog connectivity checks.
func (p *Provider) CheckConnectivity(ctx context.Context) (types.Status, error) {
	if p == nil {
		return types.StatusError, errors.ErrInferenceRequired
	}

	model, err := connectivityTestModel(p, ctx)
	if err != nil {
		return types.StatusError, err
	}

	req := &horizon.Request{
		Model:  model.Slug,
		Params: params.New(map[string]any{params.MaxTokens: int64(10)}),
		Input: []horizon.Message{
			{Role: horizon.RoleSystem, Content: "respond with one word"},
			{Role: horizon.RoleUser, Content: "ping"},
		},
	}

	rep, err := p.Generate(ctx, req)
	if err != nil {
		return types.StatusError, errors.Join(errors.ErrInferenceConnectivity, err)
	}
	if rep == nil {
		return types.StatusError, errors.ErrNoModelOutput
	}

	return types.StatusConnected, nil
}

// Returns the model to use for connectivity testing.
func connectivityTestModel(p *Provider, ctx context.Context) (*catalog.Model, error) {
	switch p.conf.ProviderType {
	case types.ProviderTypeOpenRouter:
		return retrieveConnectivityModel(p, ctx, openrouter.ConnectivityModel)
	case types.ProviderTypeOpenAI:
		return retrieveConnectivityModel(p, ctx, openai.ConnectivityModel)
	case types.ProviderTypeOpenAICompatible:
		return retrieveConnectivityModel(p, ctx, p.conf.DefaultModel)
	case types.ProviderTypeMock:
		return retrieveConnectivityModel(p, ctx, mock.ConnectivityModel)
	default:
		return nil, errors.ErrUnsupportedProviderType
	}
}

// Retrieves a model from the provider catalog by model ID.
func retrieveConnectivityModel(p *Provider, ctx context.Context, modelID string) (*catalog.Model, error) {
	model, err := p.RetrieveModel(ctx, modelID)
	if err != nil {
		return nil, errors.Join(errors.ErrCatalogConnectivity, err)
	}
	if model == nil || model.Slug == "" {
		return nil, errors.ErrModelSlugRequired
	}
	return model, nil
}

//===============================================
// Factories
//===============================================

// Creates a new inference client for the given configuration.
func newInference(conf config.Provider) (Inference, error) {
	switch conf.APIType {
	case types.APITypeMock:
		return mock.NewInference(), nil
	case types.APITypeOpenAIChatCompletions:
		return openai.NewChatCompletions(conf)
	case types.APITypeOpenAIResponses:
		return openai.NewResponses(conf)
	default:
		return nil, errors.ErrUnsupportedAPIType
	}
}

// Creates a new catalog client for the given configuration.
func newCatalog(conf config.Provider) (Catalog, error) {
	switch conf.ProviderType {
	case types.ProviderTypeMock:
		return mock.NewCatalog(), nil
	case types.ProviderTypeOpenRouter:
		return openrouter.NewCatalog(conf)
	case types.ProviderTypeOpenAI, types.ProviderTypeOpenAICompatible:
		return openai.NewCatalog(conf)
	default:
		return nil, errors.ErrUnsupportedProviderType
	}
}
