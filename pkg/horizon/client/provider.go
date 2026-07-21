package client

import (
	"context"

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
	// differ from provider to provider). Does not apply governance policies.
	Retrieve(ctx context.Context, modelID string) (*catalog.Model, error)
}

// Ensure interfaces are implemented correctly.
var (
	_ Inference = (*mock.MockInference)(nil)
	_ Inference = (*openai.ChatCompletionsClient)(nil)
	_ Inference = (*openai.ResponsesClient)(nil)

	_ Catalog = (*mock.MockCatalog)(nil)
	_ Catalog = (*openai.CatalogClient)(nil)
	_ Catalog = (*openrouter.CatalogClient)(nil)
)

//===============================================
// Provider
//===============================================

// Provider is a Horizon provider client composed of inference and catalog backends.
type Provider struct {
	conf      config.Provider
	inference Inference
	catalog   Catalog
}

// NewProvider creates a new provider client for the given configuration.
// TODO: cache the provider client and reuse it if the configuration is the same.
func NewProvider(conf config.Provider) (p *Provider, err error) {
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
func (p *Provider) RetrieveModel(ctx context.Context, modelID string) (*catalog.Model, error) {
	if p == nil || p.catalog == nil {
		return nil, errors.ErrCatalogRequired
	}
	return p.catalog.Retrieve(ctx, modelID)
}

//=============================================================================
// Connectivity
//=============================================================================

// CheckConnectivity runs basic inference and catalog connectivity checks.
func (p *Provider) CheckConnectivity(ctx context.Context) (types.Status, error) {
	if p == nil {
		return types.StatusError, errors.ErrInferenceRequired
	}

	if p.conf.ProviderType == types.ProviderTypeMock || p.conf.APIType == types.APITypeMock {
		// Mock assumes connectivity is always successful.
		return types.StatusConnected, nil
	}

	model, err := connectivityTestModel(p, ctx)
	if err != nil {
		return types.StatusError, err
	}

	req := &horizon.Request{
		Model:  model.Slug,
		Params: params.New(map[string]any{params.MaxTokens: int64(1)}),
		Input: []horizon.Message{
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
		// Fallback to the cheapest model for connectivity testing
		// when we have a generic provider.
		models, err := p.FetchCatalog(ctx)
		if err != nil {
			return nil, errors.Join(errors.ErrCatalogConnectivity, err)
		}
		model, err := cheapestCatalogModel(models)
		if err != nil {
			return nil, err
		}
		return retrieveConnectivityModel(p, ctx, model.Slug)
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

// Returns the cheapest model from the provider catalog or the first model if
// no cost data is available.
func cheapestCatalogModel(models []catalog.Model) (*catalog.Model, error) {
	if len(models) == 0 {
		return nil, errors.ErrNoCatalogModels
	}

	var fallback *catalog.Model
	var cheapest *catalog.Model
	var minCost float64
	foundCost := false

	for i := range models {
		m := &models[i]
		if m.Slug == "" {
			continue
		}
		if fallback == nil {
			fallback = m
		}
		cost, ok := connectivityModelCost(m)
		if !ok {
			continue
		}
		if !foundCost || cost < minCost {
			foundCost = true
			minCost = cost
			cheapest = m
		}
	}

	if cheapest != nil {
		return cheapest, nil
	}
	if fallback != nil {
		return fallback, nil
	}
	return nil, errors.ErrNoCatalogModels
}

// Returns the cost of a model if available.
func connectivityModelCost(m *catalog.Model) (float64, bool) {
	if m.InputCost != nil && m.OutputCost != nil {
		return *m.InputCost + *m.OutputCost, true
	}
	if m.InputCost != nil {
		return *m.InputCost, true
	}
	if m.OutputCost != nil {
		return *m.OutputCost, true
	}
	return 0, false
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
