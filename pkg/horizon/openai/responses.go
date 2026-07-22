package openai

import (
	"context"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
	"github.com/openai/openai-go/v3/shared"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client/config"
)

// Client for the OpenAI Responses API.
type ResponsesClient struct {
	client *openai.Client
}

// Creates a new [ResponsesClient] from the given client configuration.
func NewResponses(conf config.Provider) (rc *ResponsesClient, err error) {
	rc = &ResponsesClient{}
	if rc.client, err = New(conf); err != nil {
		return nil, err
	}
	return rc, nil
}

// Generates a response from the OpenAI responses API.
// TODO: implement this.
func (rc *ResponsesClient) Generate(ctx context.Context, req *horizon.Request) (out *horizon.Response, err error) {

	return out, nil
}

// Creates an [openai.responses.ResponseNewParams] body from a [horizon.Request].
//
// Handling notes:
//
// - Background: always false for Endeavor
// - Store: always false for Endeavor
// - Instructions: currently unused in Endeavor
// - ParallelToolCalls: currently unused in Endeavor (Endeavor performs tool calls directly)
// - PreviousResponseID: currently unused in Endeavor
// - User: deprecated, and so unused in Endeavor
// - ContextManagement: currently unused in Endeavor
// - Conversation: currently unused in Endeavor
// - Metadata: currently unused in Endeavor
// - Prompt: currently unused in Endeavor (Endeavor performs prompt rendering directly)
// - StreamOptions: currently unused in Endeavor (Endeavor does not use streaming)
//
// - MaxOutputTokens: This will lookup first max_output_tokens and then max_tokens.
// - Reasoning: Endeavor uses ReasoningEffort and ReasoningSummary parameters.
// - Verbosity: Is controlled by the ResponseTextConfigParam.
//
// NOTE: we have to keep this function up to date with any OpenAI API changes.
func CreateResponseNewParams(req *horizon.Request) (body responses.ResponseNewParams) {
	// TODO: handle Input
	// TODO: handle ToolChoice
	// TODO: handle Reasoning
	// TODO: handle Text.Format (output schema)
	// TODO: handle Tools
	// TODO: handle Include
	body = responses.ResponseNewParams{
		Background: openai.Bool(false),
		Store:      openai.Bool(false),
		Model:      req.Model,
	}

	// If there are no parameters on the request, return the body as is.
	if req.Params == nil || req.Params.Len() == 0 {
		return body
	}

	// This will lookup first max_output_tokens and then max_tokens.
	if maxOutputTokens, ok := req.Params.MaxOutputTokens(); ok {
		body.MaxOutputTokens = openai.Int(maxOutputTokens)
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

	if promptCacheRetention, ok := req.Params.PromptCacheRetention(); ok {
		body.PromptCacheRetention = responses.ResponseNewParamsPromptCacheRetention(promptCacheRetention)
	}

	if serviceTier, ok := req.Params.ServiceTier(); ok {
		body.ServiceTier = responses.ResponseNewParamsServiceTier(serviceTier)
	}

	if truncation, ok := req.Params.Truncation(); ok {
		body.Truncation = responses.ResponseNewParamsTruncation(truncation)
	}

	// Reasoning is only added if either ReasoningEffort or ReasoningSummary is set.
	var reasoning *shared.ReasoningParam
	if reasoningEffort, ok := req.Params.ReasoningEffort(); ok {
		reasoning = &shared.ReasoningParam{}
		reasoning.Effort = shared.ReasoningEffort(reasoningEffort)
	}

	if reasoningSummary, ok := req.Params.ReasoningSummary(); ok {
		if reasoning == nil {
			reasoning = &shared.ReasoningParam{}
		}
		reasoning.Summary = shared.ReasoningSummary(reasoningSummary)
	}

	if reasoning != nil {
		body.Reasoning = *reasoning
	}

	var text *responses.ResponseTextConfigParam
	if verbosity, ok := req.Params.Verbosity(); ok {
		text = &responses.ResponseTextConfigParam{}
		text.Verbosity = responses.ResponseTextConfigVerbosity(verbosity)
	}

	if text != nil {
		body.Text = *text
	}

	return body
}
