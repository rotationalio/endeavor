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
	"go.rtnl.ai/endeavor/pkg/cache"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

// tracer instruments HTTP calls made by this OpenRouter client.
var tracer = otel.Tracer("go.rtnl.ai/endeavor/inference/openrouter")

// Create a new OpenRouter API v1 client from the configuration.
func New(conf config.InferenceConfig) (_ *OpenRouterV1, err error) {
	if err = conf.Validate(); err != nil {
		return nil, err
	}

	c := &OpenRouterV1{
		cache: cache.NewTTL[string, *ai.Model](128),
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
	creds    Credentials
	cache    *cache.TTL[string, *ai.Model]
}

//===========================================================================
// Client Methods
//===========================================================================

const modelsEP = "/api/v1/models"

// Models lists models from the OpenRouter API and refreshes the client cache.
func (c *OpenRouterV1) Models(ctx context.Context) (models []*ai.Model, err error) {
	ctx, span, spanEnd := teltrace.StartSpan(ctx, tracer, "openrouter.models.list")
	defer func() { spanEnd("listed OpenRouter models", err) }()

	var (
		req *http.Request
		out ModelList
	)

	if req, err = c.NewRequest(ctx, http.MethodGet, modelsEP); err != nil {
		return nil, err
	}

	if _, err = c.do(req, &out); err != nil {
		return nil, err
	}

	if models, err = out.Generic(); err != nil {
		return nil, err
	}

	span.SetAttributes(attrs.Int("inference.models.count", len(models)))

	for _, m := range models {
		c.cache.Put(m.Key(), m)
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

	// Check if model is in the cache and return if it is found.
	var ok bool
	if out, ok = c.cache.Get(model); ok {
		span.SetAttributes(attrs.Bool("inference.models.cache_hit", true))
		return out, nil
	}

	span.SetAttributes(attrs.Bool("inference.models.cache_hit", false))

	// If model is not in the cache or has expired, refresh the cache and try again.
	if _, err = c.Models(ctx); err != nil {
		return nil, err
	}

	if out, ok = c.cache.Get(model); ok {
		return out, nil
	}
	return nil, ai.ErrModelNotFound
}

const balanceEP = "/api/v1/credits"

// RemainingBalance fetches remaining account credits from the provider.
func (c *OpenRouterV1) RemainingBalance(ctx context.Context, opts ...ai.Option) (_ float64, err error) {
	var (
		req *http.Request
		out CreditUsage
	)

	if req, err = c.NewRequest(ctx, http.MethodGet, balanceEP); err != nil {
		return 0, err
	}

	if _, err = c.do(req, &out); err != nil {
		return 0, err
	}

	return out.RemainingCredits(), nil
}

const chatCompletionsEP = "/api/v1/chat/completions"

// ChatComplete requests a non-streaming chat completion and maps the JSON into [ai.ChatResponse].
// It sets Usage.InferenceStart and Usage.InferenceEnd around the HTTP round trip.
func (c *OpenRouterV1) ChatComplete(ctx context.Context, model string, messages []*ai.ChatMessage, opts ...ai.Option) (response *ai.ChatResponse, err error) {
	var (
		options *ai.Options
		body    []byte
		req     *http.Request
		raw     []byte
	)

	// Parse the options.
	if options, err = ai.ParseOptions(opts...); err != nil {
		return nil, err
	}

	// Build the POST body: messages, usage flag, tools, modalities, and merged model params.
	if body, err = BuildChatCompletionJSON(model, messages, options); err != nil {
		return nil, err
	}

	// Create the HTTP request.
	if req, err = c.NewRequest(ctx, http.MethodPost, chatCompletionsEP, WithData(body), WithAccessToken(options.APIKey())); err != nil {
		return nil, err
	}

	// Trace the HTTP round-trip.
	ctx, _, chatEnd := teltrace.StartSpan(ctx, tracer, "openrouter.chat.completions",
		trace.WithAttributes(semconv.GenAIRequestModel(model)))
	defer func() { chatEnd("chat completion returned", err) }()
	req = req.WithContext(ctx)

	// Execute the HTTP request and read the response body.
	start := time.Now()
	if raw, err = c.do(req, nil); err != nil {
		return nil, err
	}
	end := time.Now()

	// Map provider JSON into ai.ChatResponse, then attach client-observed latency.
	if response, err = ParseChatCompletionResponse(ctx, raw); err != nil {
		return nil, err
	}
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
func Import(clientConfig *client.Config) (*OpenRouterV1, error) {
	if clientConfig.Type != enum.ClientTypeInference {
		return nil, fmt.Errorf("client type is not inference: %s", clientConfig.Type)
	}

	if clientConfig.Credentials == nil {
		return nil, fmt.Errorf("client credentials are required")
	}

	if clientConfig.Credentials.Type() != auth.AuthTypeAPIKey {
		return nil, fmt.Errorf("client credentials type is not api key: %s", clientConfig.Credentials.Type())
	}

	apiKey, err := clientConfig.Credentials.APIKey()
	if err != nil {
		return nil, fmt.Errorf("client api key is required: %w", err)
	}

	infer := config.InferenceConfig{
		EndpointURL: clientConfig.Endpoint,
		APIKey:      apiKey,
	}
	if err := infer.Validate(); err != nil {
		return nil, err
	}
	return New(infer)
}

// Exports the client configuration for the OpenRouter API v1 client.
// SECURITY NOTE: The credentials are stored and exported in plain text!
func (c *OpenRouterV1) Export() (*client.Config, error) {
	token, err := c.creds.AccessToken()
	if err != nil {
		return nil, err
	}

	return &client.Config{
		ID:          ulid.Zero, // ID is not used for OpenRouter API v1 clients
		Type:        enum.ClientTypeInference,
		Name:        "Rotational.ai OpenRouter API v1 Client",
		Endpoint:    c.endpoint.String(),
		Credentials: credentials.APIKey(token),
	}, nil
}

// ===========================================================================
// Credentials
// ===========================================================================
