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
	//TODO: add OpenRouter and OpenAI catalog clients.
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

// Config returns the configuration for this provider client.
func (p *Provider) Config() config.Provider {
	if p == nil {
		return config.Provider{}
	}
	return p.conf
}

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

// CheckConnectivity runs basic inference and catalog connectivity checks.
func (p *Provider) CheckConnectivity(_ context.Context) (types.Status, error) {
	// TODO: run basic inference and catalog connectivity checks.
	return types.StatusUnknown, errors.ErrNotImplemented
}

//===============================================
// Factories
//===============================================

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

func newCatalog(conf config.Provider) (Catalog, error) {
	switch conf.ProviderType {
	case types.ProviderTypeMock:
		return mock.NewCatalog(), nil
	case types.ProviderTypeOpenRouter:
		// TODO: return openrouter catalog client.
		return nil, errors.ErrUnsupportedProviderType
	case types.ProviderTypeOpenAI, types.ProviderTypeOpenAICompatible:
		// TODO: return openai catalog client.
		return nil, errors.ErrUnsupportedProviderType
	default:
		return nil, errors.ErrUnsupportedProviderType
	}
}
