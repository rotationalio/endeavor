package mock

import (
	"context"
	"errors"

	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/ulid"
)

var (
	ErrNotImplemented = errors.New("mock function is not implemented")
)

// Client is a mock inference client. Set the On* functions to mock the behavior of the client.
type Client struct {
	OnModels             func(ctx context.Context) ([]*ai.Model, error)
	OnModelInfo          func(ctx context.Context, model string) (*ai.Model, error)
	OnBalance            func(ctx context.Context, opts ...ai.Option) (float64, error)
	OnChatComplete       func(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (*ai.ChatResponse, error)
	OnChatCompleteStream func(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (chan *ai.ChatResponse, error)
	OnChatCompleteBatch  func(ctx context.Context, model string, messages [][]*ai.ChatMessage, opts ...ai.Option) ([]*ai.ChatResponse, error)
}

// New creates a new mock inference client.
func New() *Client {
	return &Client{}
}

func (c *Client) Models(ctx context.Context) ([]*ai.Model, error) {
	if c.OnModels != nil {
		return c.OnModels(ctx)
	}
	return nil, ErrNotImplemented
}

func (c *Client) ModelInfo(ctx context.Context, model string) (*ai.Model, error) {
	if c.OnModelInfo != nil {
		return c.OnModelInfo(ctx, model)
	}
	return nil, ErrNotImplemented
}

func (c *Client) RemainingBalance(ctx context.Context, opts ...ai.Option) (float64, error) {
	if c.OnBalance != nil {
		return c.OnBalance(ctx, opts...)
	}
	return 0, ErrNotImplemented
}

func (c *Client) ChatComplete(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (*ai.ChatResponse, error) {
	if c.OnChatComplete != nil {
		return c.OnChatComplete(ctx, model, messages, opts...)
	}
	return nil, ErrNotImplemented
}

func (c *Client) ChatCompleteStream(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (chan *ai.ChatResponse, error) {
	if c.OnChatCompleteStream != nil {
		return c.OnChatCompleteStream(ctx, model, messages, opts...)
	}
	return nil, ErrNotImplemented
}

func (c *Client) ChatCompleteBatch(ctx context.Context, model string, messages [][]*ai.ChatMessage, opts ...ai.Option) ([]*ai.ChatResponse, error) {
	if c.OnChatCompleteBatch != nil {
		return c.OnChatCompleteBatch(ctx, model, messages, opts...)
	}
	return nil, ErrNotImplemented
}

// ===========================================================================
// Import and Export
// ===========================================================================

// Ignores the client configuration and returns a freshly created mock client.
func Import(_ *config.Provider) (*Client, error) {
	return New(), nil
}

// Returns a new provider configuration that is useless for anything other than mocking.
func (c *Client) Export() (*config.Provider, error) {
	return &config.Provider{
		ID:                ulid.MakeSecure(),
		Name:              "Mock Client",
		APIType:           types.APITypeMock,
		ProviderType:      types.ProviderTypeMock,
		InferenceEndpoint: "mock://localhost:8080",
		Credentials:       credentials.APIKey("mock"),
	}, nil
}
