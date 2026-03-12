package inference

import (
	"context"
	"net/url"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	horizonconfig "go.rtnl.ai/endeavor/pkg/horizon/config"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/inference/mock"
	"go.rtnl.ai/endeavor/pkg/inference/openrouter/api/v1"
)

func New(conf config.InferenceConfig) (_ Client, err error) {
	var url *url.URL
	if url, err = url.Parse(conf.EndpointURL); err != nil {
		return nil, err
	}

	switch url.Scheme {
	case Mock:
		return mock.New(), nil
	case HTTP, HTTPS:
		return api.New(conf)
	}

	return nil, errors.ErrUnknownScheme
}

// Client is an interface for LLM inference using a remote service.
type Client interface {
	Models(ctx context.Context) ([]*ai.Model, error)
	ModelInfo(ctx context.Context, model string) (*ai.Model, error)
	RemainingBalance(ctx context.Context, opts ...ai.Option) (float64, error)

	// Text generation methods
	Generate(ctx context.Context, model string, prompt string, opts ...ai.Option) (*ai.TextResponse, error)
	GenerateStream(ctx context.Context, model string, prompt string, opts ...ai.Option) (chan *ai.TextResponse, error)
	GenerateBatch(ctx context.Context, model string, prompts []string, opts ...ai.Option) ([]*ai.TextResponse, error)

	// Chat completion methods
	ChatComplete(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (*ai.ChatResponse, error)
	ChatCompleteStream(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (chan *ai.ChatResponse, error)
	ChatCompleteBatch(ctx context.Context, model string, messages [][]*ai.ChatMessage, opts ...ai.Option) ([]*ai.ChatResponse, error)

	// Export to a client configuration
	Export() (*horizonconfig.ClientConfig, error)
}

// Ensure that all clients implement the Client interface.
var (
	_ Client = (*mock.Client)(nil)
	_ Client = (*api.OpenRouterV1)(nil)
)
