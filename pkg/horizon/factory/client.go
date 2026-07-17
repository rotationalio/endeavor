package factory

import (
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/mock"
	"go.rtnl.ai/endeavor/pkg/horizon/openai"
	"go.rtnl.ai/endeavor/pkg/horizon/openrouter"
)

// Returns a new [InferenceAPI] for the given provider and credentials. Uses
// [models.Provider.APIType] to determine the appropriate client implementation.
func NewInferenceClient(config Config) (InferenceAPI, error) {
	switch config.APIType {
	case enum.APITypeMock:
		return &mock.MockInferenceClient{}, nil
	case enum.APITypeOpenAIChatCompletions:
		return openai.NewChatCompletions(config)
	case enum.APITypeOpenAIResponses:
		return openai.NewResponses(config)
	default:
		return nil, errors.ErrUnsupportedAPIType
	}
}

// Returns a new [CatalogAPI] for the given provider and credentials. Uses
// [models.Provider.ProviderType] to determine the appropriate client implementation.
func NewCatalogClient(config Config) (CatalogAPI, error) {
	switch config.ProviderType {
	case enum.ProviderTypeMock:
		return &mock.MockCatalogClient{}, nil
	case enum.ProviderTypeOpenRouter:
		return openrouter.NewCatalogClient(config.CatalogURL(), config.Credentials)
	case enum.ProviderTypeOpenAI, enum.ProviderTypeOpenAICompatible:
		return openai.NewCatalogClient(config.CatalogURL(), config.Credentials)
	default:
		return nil, errors.ErrUnsupportedProviderType
	}
}
