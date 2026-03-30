package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"go.opentelemetry.io/otel"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg/api/v1/credentials"
	"go.rtnl.ai/endeavor/pkg/cache"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

// tracer instruments HTTP calls made by this OpenRouter client.
var tracer = otel.Tracer("go.rtnl.ai/endeavor/inference/openrouter")

// Create a new OpenRouter API v1 client from the configuration.
func New(conf config.InferenceConfig) (_ *OpenRouterV1, err error) {
	c := &OpenRouterV1{
		cache: cache.NewLRU(),
	}
	if c.endpoint, err = url.Parse(conf.EndpointURL); err != nil {
		return nil, err
	}

	c.client = &http.Client{
		Transport:     nil,
		CheckRedirect: nil,
		Timeout:       30 * time.Second,
	}
	c.creds = &APIKeyCreds{
		apiKey: conf.APIKey,
	}

	return c, nil
}

// OpenRouterV1 implements a high level Open Router client using HTTP requests
type OpenRouterV1 struct {
	endpoint *url.URL
	client   *http.Client
	creds    credentials.Credentials
	cache    *cache.LRU
}

//===========================================================================
// Client Methods
//===========================================================================

const modelsEP = "/api/v1/models"

// Models lists models from the OpenRouter API and refreshes the client cache.
func (c *OpenRouterV1) Models(ctx context.Context) (models []*ai.Model, err error) {
	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "openrouter.models.list")
	defer func() { spanEnd("listed OpenRouter models", err) }()

	var req *http.Request
	if req, err = c.NewRequest(ctx, http.MethodGet, modelsEP); err != nil {
		return nil, err
	}

	var (
		rep *http.Response
		out ModelList
	)
	if rep, err = c.Do(req, &out); err != nil {
		return nil, err
	}
	defer rep.Body.Close()

	if models, err = out.Generic(); err != nil {
		return nil, err
	}

	span.SetAttributes(teltrace.EndeavorInt("inference.models.count", len(models)))

	for _, m := range models {
		c.cache.Add(m)
	}

	return models, nil
}

// ModelInfo returns metadata for a single model, using the cache or refreshing via Models.
//
// TODO: OpenRouter does not expose a dedicated model-info endpoint; this uses the list endpoint.
func (c *OpenRouterV1) ModelInfo(ctx context.Context, model string) (out *ai.Model, err error) {
	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "openrouter.models.info",
		trace.WithAttributes(semconv.GenAIRequestModel(model)))
	defer func() { spanEnd("resolved OpenRouter model", err) }()

	var obj any
	// Check if model is in the cache and return if it is found.
	if obj = c.cache.Get(model); obj != nil {
		if out, ok := obj.(*ai.Model); ok {
			span.SetAttributes(teltrace.EndeavorBool("inference.models.cache_hit", true))
			return out, nil
		}
	}

	span.SetAttributes(teltrace.EndeavorBool("inference.models.cache_hit", false))

	// If model is not in the cache or has expired, refresh the cache and try again.
	if _, err = c.Models(ctx); err != nil {
		return nil, err
	}

	if obj = c.cache.Get(model); obj != nil {
		if out, ok := obj.(*ai.Model); ok {
			return out, nil
		}
	}

	return nil, ai.ErrModelNotFound
}

const balanceEP = "/api/v1/credits"

func (c *OpenRouterV1) RemainingBalance(ctx context.Context, opts ...ai.Option) (_ float64, err error) {
	var req *http.Request
	if req, err = c.NewRequest(ctx, http.MethodGet, balanceEP); err != nil {
		return 0, err
	}

	var (
		rep *http.Response
		out CreditUsage
	)
	if rep, err = c.Do(req, &out); err != nil {
		return 0, err
	}
	defer rep.Body.Close()

	return out.RemainingCredits(), nil
}

func (c *OpenRouterV1) Generate(ctx context.Context, model string, prompt string, opts ...ai.Option) (*ai.TextResponse, error) {
	return nil, &ErrorResponse{
		Details: ErrorDetails{
			Code:    http.StatusNotImplemented,
			Message: "client method not implemented",
		},
	}
}

func (c *OpenRouterV1) GenerateStream(ctx context.Context, model string, prompt string, opts ...ai.Option) (chan *ai.TextResponse, error) {
	return nil, &ErrorResponse{
		Details: ErrorDetails{
			Code:    http.StatusNotImplemented,
			Message: "client method not implemented",
		},
	}
}

func (c *OpenRouterV1) GenerateBatch(ctx context.Context, model string, prompts []string, opts ...ai.Option) ([]*ai.TextResponse, error) {
	return nil, &ErrorResponse{
		Details: ErrorDetails{
			Code:    http.StatusNotImplemented,
			Message: "client method not implemented",
		},
	}
}

const chatCompletionsEP = "/api/v1/chat/completions"

// ChatComplete performs a non-streaming chat completion against OpenRouter.
func (c *OpenRouterV1) ChatComplete(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (response *ai.ChatResponse, err error) {
	var options *ai.Options
	if options, err = ai.ParseOptions(opts...); err != nil {
		return nil, err
	}

	// Create request body from the parameters
	in := &ChatCompletionRequest{
		Model:    model,
		Usage:    UsageRequest{Include: options.ReturnUsage()},
		Messages: make([]Message, 0, len(messages)),
		Tools:    options.Tools(),
	}

	for _, msg := range messages {
		in.Messages = append(in.Messages, Message{
			Role:       msg.Role,
			Content:    msg.Content,
			ToolCalls:  msg.ToolCalls,
			ToolCallID: msg.ToolCallID,
		})
	}

	if err = in.ParseParams(options.Params()); err != nil {
		return nil, err
	}

	var req *http.Request
	start := time.Now()
	if req, err = c.NewRequest(ctx, http.MethodPost, chatCompletionsEP, WithData(in), WithAccessToken(options.APIKey())); err != nil {
		return nil, err
	}

	var out ChatCompletionResponse
	ctx, _, chatEnd := teltrace.StartSpan(ctx, tracer, "openrouter.chat.completions",
		trace.WithAttributes(semconv.GenAIRequestModel(model)))
	defer func() { chatEnd("chat completion returned", err) }()
	req = req.WithContext(ctx)
	if _, err = c.Do(req, &out); err != nil {
		return nil, err
	}
	end := time.Now()

	// Convert the API response to a generic AI response with usage info
	response = out.Generic()
	response.Usage.InferenceStart = start
	response.Usage.InferenceEnd = end
	return response, nil
}

func (c *OpenRouterV1) ChatCompleteStream(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (chan *ai.ChatResponse, error) {
	return nil, &ErrorResponse{
		Details: ErrorDetails{
			Code:    http.StatusNotImplemented,
			Message: "client method not implemented",
		},
	}
}

func (c *OpenRouterV1) ChatCompleteBatch(ctx context.Context, model string, messages [][]*ai.ChatMessage, opts ...ai.Option) ([]*ai.ChatResponse, error) {
	return nil, &ErrorResponse{
		Details: ErrorDetails{
			Code:    http.StatusNotImplemented,
			Message: "client method not implemented",
		},
	}
}

// ===========================================================================
// Import and Export
// ===========================================================================

// Creates a new OpenRouter API v1 client from a client configuration.
func Import(clientConfig *horizon.ClientConfig) (*OpenRouterV1, error) {
	if clientConfig.Type != enum.ClientTypeInference {
		return nil, fmt.Errorf("client type is not inference: %s", clientConfig.Type)
	}

	if clientConfig.Credentials == nil {
		return nil, fmt.Errorf("client credentials are required")
	}

	if clientConfig.Credentials.Type != enum.CredentialsTypeAPIKey {
		return nil, fmt.Errorf("client credentials type is not api key: %s", clientConfig.Credentials.Type)
	}

	if clientConfig.Credentials.APIKey == "" {
		return nil, fmt.Errorf("client api key is required")
	}

	return New(config.InferenceConfig{
		EndpointURL: clientConfig.Endpoint,
		APIKey:      clientConfig.Credentials.APIKey,
	})
}

// Exports the client configuration for the OpenRouter API v1 client.
// SECURITY NOTE: The credentials are stored and exported in plain text!
func (c *OpenRouterV1) Export() (*horizon.ClientConfig, error) {
	token, err := c.creds.AccessToken()
	if err != nil {
		return nil, err
	}

	return &horizon.ClientConfig{
		ID:       ulid.Zero, // ID is not used for OpenRouter API v1 clients
		Type:     enum.ClientTypeInference,
		Name:     "Rotational.ai OpenRouter API v1 Client",
		Endpoint: c.endpoint.String(),
		Credentials: &horizon.Credentials{
			Type:   enum.CredentialsTypeAPIKey,
			APIKey: token,
		},
	}, nil
}
