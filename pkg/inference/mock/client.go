package mock

import (
	"context"
	"errors"
	"net/url"

	"go.rtnl.ai/endeavor/pkg/enum"
	horizonconfig "go.rtnl.ai/endeavor/pkg/horizon/config"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/ulid"
)

var (
	ErrNotImplemented = errors.New("mock function is not implemented")
)

type Client struct {
	modelsFunc             func(ctx context.Context) ([]*ai.Model, error)
	modelInfoFunc          func(ctx context.Context, model string) (*ai.Model, error)
	balanceFunc            func(ctx context.Context, opts ...ai.Option) (float64, error)
	generateFunc           func(ctx context.Context, model string, prompt string, opts ...ai.Option) (*ai.TextResponse, error)
	generateStreamFunc     func(ctx context.Context, model string, prompt string, opts ...ai.Option) (chan *ai.TextResponse, error)
	generateBatchFunc      func(ctx context.Context, model string, prompts []string, opts ...ai.Option) ([]*ai.TextResponse, error)
	chatCompleteFunc       func(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (*ai.ChatResponse, error)
	chatCompleteStreamFunc func(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (chan *ai.ChatResponse, error)
	chatCompleteBatchFunc  func(ctx context.Context, model string, messages [][]*ai.ChatMessage, opts ...ai.Option) ([]*ai.ChatResponse, error)
}

// New creates a new mock inference client.
func New() *Client {
	return &Client{}
}

func (c *Client) Models(ctx context.Context) ([]*ai.Model, error) {
	if c.modelsFunc != nil {
		return c.modelsFunc(ctx)
	}
	return nil, ErrNotImplemented
}

func (c *Client) ModelInfo(ctx context.Context, model string) (*ai.Model, error) {
	if c.modelInfoFunc != nil {
		return c.modelInfoFunc(ctx, model)
	}
	return nil, ErrNotImplemented
}

func (c *Client) RemainingBalance(ctx context.Context, opts ...ai.Option) (float64, error) {
	if c.balanceFunc != nil {
		return c.balanceFunc(ctx, opts...)
	}
	return 0, ErrNotImplemented
}

func (c *Client) Generate(ctx context.Context, model string, prompt string, opts ...ai.Option) (*ai.TextResponse, error) {
	if c.generateFunc != nil {
		return c.generateFunc(ctx, model, prompt, opts...)
	}
	return nil, ErrNotImplemented
}

func (c *Client) SetRemainingBalanceFunc(f func(ctx context.Context, opts ...ai.Option) (float64, error)) {
	c.balanceFunc = f
}

func (c *Client) GenerateStream(ctx context.Context, model string, prompt string, opts ...ai.Option) (chan *ai.TextResponse, error) {
	if c.generateStreamFunc != nil {
		return c.generateStreamFunc(ctx, model, prompt, opts...)
	}
	return nil, ErrNotImplemented
}

func (c *Client) GenerateBatch(ctx context.Context, model string, prompts []string, opts ...ai.Option) ([]*ai.TextResponse, error) {
	if c.generateBatchFunc != nil {
		return c.generateBatchFunc(ctx, model, prompts, opts...)
	}
	return nil, ErrNotImplemented
}

func (c *Client) ChatComplete(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (*ai.ChatResponse, error) {
	if c.chatCompleteFunc != nil {
		return c.chatCompleteFunc(ctx, model, messages, opts...)
	}
	return nil, ErrNotImplemented
}

func (c *Client) ChatCompleteStream(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (chan *ai.ChatResponse, error) {
	if c.chatCompleteStreamFunc != nil {
		return c.chatCompleteStreamFunc(ctx, model, messages, opts...)
	}
	return nil, ErrNotImplemented
}

func (c *Client) ChatCompleteBatch(ctx context.Context, model string, messages [][]*ai.ChatMessage, opts ...ai.Option) ([]*ai.ChatResponse, error) {
	if c.chatCompleteBatchFunc != nil {
		return c.chatCompleteBatchFunc(ctx, model, messages, opts...)
	}
	return nil, ErrNotImplemented
}

func (c *Client) SetModelsFunc(f func(ctx context.Context) ([]*ai.Model, error)) {
	c.modelsFunc = f
}

func (c *Client) SetBalanceFunc(f func(ctx context.Context, opts ...ai.Option) (float64, error)) {
	c.balanceFunc = f
}

func (c *Client) SetGenerateFunc(f func(ctx context.Context, model string, prompt string, opts ...ai.Option) (*ai.TextResponse, error)) {
	c.generateFunc = f
}

func (c *Client) SetGenerateStreamFunc(f func(ctx context.Context, model string, prompt string, opts ...ai.Option) (chan *ai.TextResponse, error)) {
	c.generateStreamFunc = f
}

func (c *Client) SetGenerateBatchFunc(f func(ctx context.Context, model string, prompts []string, opts ...ai.Option) ([]*ai.TextResponse, error)) {
	c.generateBatchFunc = f
}

func (c *Client) SetChatCompleteFunc(f func(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (*ai.ChatResponse, error)) {
	c.chatCompleteFunc = f
}

func (c *Client) SetChatCompleteStreamFunc(f func(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (chan *ai.ChatResponse, error)) {
	c.chatCompleteStreamFunc = f
}

func (c *Client) SetChatCompleteBatchFunc(f func(ctx context.Context, model string, messages [][]*ai.ChatMessage, opts ...ai.Option) ([]*ai.ChatResponse, error)) {
	c.chatCompleteBatchFunc = f
}

// ===========================================================================
// Import and Export
// ===========================================================================

// Ignores the client configuration and returns a freshly created mock client.
func Import(clientConfig *horizonconfig.ClientConfig) (*Client, error) {
	return New(), nil
}

// Returns a new client configuration that is useless for anything other than mocking.
func (c *Client) Export() (*horizonconfig.ClientConfig, error) {
	return &horizonconfig.ClientConfig{
		ID:   ulid.MakeSecure(),
		Type: enum.ClientTypeInference,
		Name: "Mock Client",
		Endpoint: url.URL{
			Scheme: "mock",
			Host:   "localhost:8080",
		},
		Credentials: &horizonconfig.Credentials{
			Type:   enum.CredentialsTypeAPIKey,
			APIKey: "mock",
		},
	}, nil
}
