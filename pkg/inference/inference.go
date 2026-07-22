// Package inference provides provider-agnostic LLM chat, model listing, and account helpers.
// Application code should depend on [New], [Client], and the [inference/ai] package for messages,
// options, and responses—not on pkg/inference/openrouter or other client implementation packages.
//
// # Client construction
//
// [New] accepts [config.InferenceConfig]. The endpoint URL’s scheme picks the implementation:
// "mock" uses [mock.New] (URLs like mock://…); "http" and "https" use the OpenRouter v1 client under
// openrouter/api/v1. Configuration is usually driven by ENDEAVOR_INFERENCE_ENDPOINT_URL and
// ENDEAVOR_INFERENCE_API_KEY (see the config package).
//
// # Client interface
//
// [Client] groups remote operations: [Client.Models] and [Client.ModelInfo] return [ai.Model]
// metadata; [Client.RemainingBalance] reports credits; [Client.ChatComplete],
// [Client.ChatCompleteStream], and [Client.ChatCompleteBatch] run chat with [ai.ChatMessage] slices and
// optional [ai.Option] values; [Client.Export] produces a [config.Provider] for downstream use.
//
// # Messages and multimodal input
//
// Build turns with [ai.ChatMessage]. If [ai.ChatMessage.Parts] is empty, [ai.ChatMessage.Content]
// carries plain user text. For multimodal input, use [ai.ContentPart] values with kinds such as
// [ai.PartKindText], [ai.PartKindImageURL], [ai.PartKindInputAudio], [ai.PartKindFile], and
// [ai.PartKindVideoURL]. Assistant replies may populate [ai.ChatMessage.Parts] with text, image,
// audio, file, or video-shaped segments; callers that need a single string can join text parts or read
// [ai.ChatMessage.Content] when appropriate.
//
// Options are applied via [ai.ParseOptions] (or passed through to methods that accept variadic
// [ai.Option] values). Common options include [ai.ReturnUsage], [ai.WithTools],
// [ai.WithOutputModalities], [ai.WithImageConfigJSON], and [ai.WithParams]. For OpenRouter request
// JSON, [ai.WithParams] is merged last: any key in that map overrides duplicate top-level fields
// (including model and messages if present).
//
// Chat outcomes use [ai.ChatResponse]; [ai.Usage] includes standard token and cost fields when the
// provider sends them, and [ai.Usage.Extra] holds the raw provider usage object as JSON. [ai.Tool]
// and related types, plus package-level errors, live in the same ai package.
//
// # Mock client
//
// The mock implementation returns [mock.ErrNotImplemented] until you set the corresponding On*
// function field on [mock.Client] to stub behavior.
//
// # Tests
//
// Optional live OpenRouter tests use -tags=openrouter_integration; they skip when credentials are
// missing, so plain go test ./... does not call the network. Use go test -short to skip them. See
// openrouter/api/v1/.env.template for variables (copy to .env there or export them). Example from
// the repository root:
//
//	go test -tags=openrouter_integration -v ./pkg/inference/openrouter/api/v1/...
package inference

import (
	"context"
	"net/url"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	clientconfig "go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/inference/mock"
	"go.rtnl.ai/endeavor/pkg/inference/openrouter/api/v1"
)

func New(conf config.InferenceConfig) (_ Client, err error) {
	if err = conf.Validate(); err != nil {
		return nil, err
	}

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
	// Model management methods
	Models(ctx context.Context) ([]*ai.Model, error)
	ModelInfo(ctx context.Context, model string) (*ai.Model, error)

	// Account management methods
	RemainingBalance(ctx context.Context, opts ...ai.Option) (float64, error)

	// Chat completion methods
	ChatComplete(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (*ai.ChatResponse, error)
	ChatCompleteStream(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (chan *ai.ChatResponse, error)
	ChatCompleteBatch(ctx context.Context, model string, messages [][]*ai.ChatMessage, opts ...ai.Option) ([]*ai.ChatResponse, error)

	// Export to a provider configuration
	Export() (*clientconfig.Provider, error)
}

// Ensure that all clients implement the Client interface.
var (
	_ Client = (*mock.Client)(nil)
	_ Client = (*api.OpenRouterV1)(nil)
)
