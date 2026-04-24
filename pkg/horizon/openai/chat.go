package openai

import (
	"context"
	"errors"

	"github.com/openai/openai-go/v3"
	oai "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
)

type ChatCompletionsClient struct {
	client *oai.Client
}

func NewChatCompletions(conf client.Config) (cc *ChatCompletionsClient, err error) {
	cc = &ChatCompletionsClient{}
	if cc.client, err = New(conf); err != nil {
		return nil, err
	}
	return cc, nil
}

func (cc *ChatCompletionsClient) Generate(ctx context.Context, req *horizon.Request) (out *horizon.Response, err error) {
	// Create the request body to send via the OpenAI chat completions API.
	body := CreateChatCompletionsBody(req)

	// Execute the chat completions API request.
	var completion *oai.ChatCompletion
	if completion, err = cc.client.Chat.Completions.New(ctx, body, option.WithRequestTimeout(client.DefaultTimeout)); err != nil {
		// TODO: handle errors in a standardized way
		return nil, err
	}

	// TODO: Handle the messages that might be returned
	if len(completion.Choices) == 0 {
		return nil, errors.New("no choices returned")
	}

	return out, nil
}

// Create a openai.ChatCompletionNewParams body from a horizon.Request.
//
// Handling notes follow.
//
// - Store: always false for Endeavor
// - ParallelToolCalls: currently unused in Endeavor (Endeavor performs tool calls directly)
// - User: deprecated, and so unused in Endeavor
// - Metadata: currently unused in Endeavor
// - Modalities: currently unused in Endeavor (may be implemented in the future)
// - StreamOptions: currently unused in Endeavor (Endeavor does not use streaming)
// - FunctionCall: deprecated, and so unused in Endeavor
// - Functions: deprecated, and so unused in Endeavor
// - Prediction: currently unused in Endeavor (may be implemented in the future)
//
// - MaxCompletionTokens: will lookup first max_completion_tokens and then max_tokens.
// - MaxTokens: only set if specified directly because it is deprecated.
// - N: always set to 1 because in an Endeavor context, we only ever want a single generation.
//
// NOTE: we have to keep this function up to date with any OpenAI API changes.
func CreateChatCompletionsBody(req *horizon.Request) (body oai.ChatCompletionNewParams) {
	// TODO: handle Messages
	// TODO: handle ResponseFormat
	// TODO: handle Tools
	// TODO: handle ToolChoice
	// TODO: handle Audio
	// TODO: handle WebSearchOptions
	body = oai.ChatCompletionNewParams{
		Store: openai.Bool(false),
		Model: req.Model,
		N:     openai.Int(1), // In an Endeavor context, we only ever want a single generation.
	}

	// If there are no parameters on the request, return the body as is.
	if req.Params == nil || req.Params.Len() == 0 {
		return body
	}

	// Handle all of the parameters on the request.
	if frequencyPenalty, ok := req.Params.FrequencyPenalty(); ok {
		body.FrequencyPenalty = openai.Float(frequencyPenalty)
	}

	if logProbs, ok := req.Params.LogProbs(); ok {
		body.Logprobs = openai.Bool(logProbs)
	}

	// This will lookup first max_completion_tokens and then max_tokens.
	// NOTE: max_tokens is deprecated and not used in the chat_completions API.
	if maxTokens, ok := req.Params.MaxCompletionTokens(); ok {
		body.MaxCompletionTokens = openai.Int(maxTokens)
	}

	// If max_tokens is specifically set, then add it to the body.
	// See above: max_completion_tokens should be used instead.
	if maxTokens, ok := req.Params.MaxTokens(); ok {
		body.MaxTokens = openai.Int(maxTokens)
	}

	if presencePenalty, ok := req.Params.PresencePenalty(); ok {
		body.PresencePenalty = openai.Float(presencePenalty)
	}

	if seed, ok := req.Params.Seed(); ok {
		body.Seed = openai.Int(seed)
	}

	if temperature, ok := req.Params.Temperature(); ok {
		body.Temperature = openai.Float(temperature)
	}

	if topLogProbs, ok := req.Params.TopLogProbs(); ok {
		body.TopLogprobs = openai.Int(topLogProbs)
	}

	if topP, ok := req.Params.TopP(); ok {
		body.TopP = openai.Float(topP)
	}

	if promptCacheKey, ok := req.Params.PromptCacheKey(); ok {
		body.PromptCacheKey = openai.String(promptCacheKey)
	}

	if safetyIdentifier, ok := req.Params.SafetyIdentifier(); ok {
		body.SafetyIdentifier = openai.String(safetyIdentifier)
	}

	if logitBias, ok := req.Params.LogitBias(); ok {
		body.LogitBias = logitBias
	}

	if promptCacheRetention, ok := req.Params.PromptCacheRetention(); ok {
		body.PromptCacheRetention = openai.ChatCompletionNewParamsPromptCacheRetention(promptCacheRetention)
	}

	if reasoningEffort, ok := req.Params.ReasoningEffort(); ok {
		body.ReasoningEffort = shared.ReasoningEffort(reasoningEffort)
	}

	if serviceTier, ok := req.Params.ServiceTier(); ok {
		body.ServiceTier = openai.ChatCompletionNewParamsServiceTier(serviceTier)
	}

	if verbosity, ok := req.Params.Verbosity(); ok {
		body.Verbosity = openai.ChatCompletionNewParamsVerbosity(verbosity)
	}

	return body
}
