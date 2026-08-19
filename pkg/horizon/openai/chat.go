package openai

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
)

var (
	ErrNoChatCompletions = errors.New("no chat completions choices returned")
)

// Client for the OpenAI Chat Completions API.
type ChatCompletionsClient struct {
	client *openai.Client
}

// Creates a new [ChatCompletionsClient] from the given client configuration.
func NewChatCompletions(conf config.Provider) (cc *ChatCompletionsClient, err error) {
	cc = &ChatCompletionsClient{}
	if cc.client, err = New(conf); err != nil {
		return nil, err
	}
	return cc, nil
}

// Generate generates a response from the OpenAI chat completions API.
func (cc *ChatCompletionsClient) Generate(ctx context.Context, req *horizon.Request) (out *horizon.Response, err error) {
	// Create the request body to send via the OpenAI chat completions API.
	var body openai.ChatCompletionNewParams
	if body, err = ChatCompletionsBody(req); err != nil {
		return nil, err
	}

	// Execute the chat completions API request.
	var completion *openai.ChatCompletion
	if completion, err = cc.client.Chat.Completions.New(ctx, body, option.WithRequestTimeout(config.DefaultTimeout)); err != nil {
		// TODO: handle errors in a standardized way
		return nil, err
	}

	if len(completion.Choices) == 0 {
		return nil, ErrNoChatCompletions
	}

	// TODO: Better handling of the Usage data, just collecting simple info right now.
	out = &horizon.Response{
		ID:    completion.ID,
		Model: completion.Model,
		Usage: horizon.Usage{
			InputTokens:  completion.Usage.PromptTokens,
			OutputTokens: completion.Usage.CompletionTokens,
			TotalTokens:  completion.Usage.TotalTokens,
		},
		Created: time.Unix(completion.Created, 0),
		Meta:    make(map[string]any),
	}

	// Include API cost if provided
	// TODO: The OpenAI Go SDK isn't properly reporting fields as valid, so we have to
	// do the valid checking manually.
	if cost, ok := completion.Usage.JSON.ExtraFields["cost"]; ok && cost.Raw() != "" {
		if out.Usage.APICost, err = strconv.ParseFloat(cost.Raw(), 64); err != nil {
			return nil, err
		}
	}

	// Update the metdata data of the response.
	out.Meta.PutString("object", completion.Object)
	out.Meta.PutString("service_tier", completion.ServiceTier)

	for _, choice := range completion.Choices {
		msg := horizon.Output{
			Role: horizon.RoleAssistant, // Always assistant role for chat completions.
			Type: FinishReasonType(choice.FinishReason),
			Meta: make(horizon.Meta),
		}

		// TODO: Don't add empty index or logprobs to metadata.
		msg.Meta.PutString("finish_reason", choice.FinishReason)
		msg.Meta["index"] = choice.Index
		msg.Meta["logprobs"] = choice.Logprobs

		// The message can contain content or refusal (and possibly both). If there is
		// no content but a refusal, the refusal is the content.
		msg.Content = choice.Message.Content
		if choice.Message.Refusal != "" {
			// If there is a refusal set it in the output message
			if msg.Content == "" {
				msg.Content = choice.Message.Refusal
			} else {
				msg.Meta["refusal"] = choice.Message.Refusal
			}

			// If there is a refusal, set the type to refusal if set to message or unknown.
			if msg.Type == horizon.OutputUnknown || msg.Type == horizon.OutputMessage {
				msg.Type = horizon.OutputRefusal
			}
		}

		// Handle annotations on the message (which in chat completions is always URL citations)
		if len(choice.Message.Annotations) > 0 {
			msg.Citations = make([]horizon.Citation, 0, len(choice.Message.Annotations))
			for _, annotation := range choice.Message.Annotations {
				msg.Citations = append(msg.Citations, horizon.Citation{
					StartIndex: annotation.URLCitation.StartIndex,
					EndIndex:   annotation.URLCitation.EndIndex,
					Title:      annotation.URLCitation.Title,
					URL:        annotation.URLCitation.URL,
				})
			}
		}

		// TODO: Handle Audio if set
		// TODO: Handle ToolCalls if set

		var images []*horizon.Attachment
		if images, err = chatCompletionImageAttachments(choice.Message); err != nil {
			return nil, err
		}
		out.Attachments = append(out.Attachments, images...)

		out.Output = append(out.Output, msg)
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
func ChatCompletionsBody(req *horizon.Request) (body openai.ChatCompletionNewParams, err error) {
	// TODO: handle Tools
	// TODO: handle ToolChoice
	// TODO: handle Audio
	// TODO: handle WebSearchOptions
	body = openai.ChatCompletionNewParams{
		Store: openai.Bool(false),
		Model: req.Model,
		N:     openai.Int(1), // In an Endeavor context, we only ever want a single generation.
	}

	if body.Messages, err = ChatCompletionsMessages(req.Input, req.Attachments); err != nil {
		return body, err
	}

	// Image-output models (for example OpenRouter Gemini image) need the
	// modalities field so the provider returns generated images. Do not send
	// response_format; image models typically reject type=text.
	if req.OutputSchema != nil && req.OutputSchema.MimeType.IsImage() {
		body.Modalities = []string{"image", "text"}
	} else if body.ResponseFormat, err = ChatCompletionsResponseFormat(req.OutputSchema); err != nil {
		return body, err
	}

	// If there are no parameters on the request, return the body as is.
	if req.Params == nil || req.Params.Len() == 0 {
		return body, nil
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

	return body, nil
}

// Creates a list of OpenAI chat completion messages from a list of Horizon
// messages. Image attachments are read from on-disk file:// URIs (Media.URI),
// base64 encoded, and sent as an extra user message of image_url data URLs.
//
// NOTE: the `Name` field is not supported by Horizon.
func ChatCompletionsMessages(in []horizon.Message, attachments []*horizon.Attachment) (out []openai.ChatCompletionMessageParamUnion, err error) {
	out = make([]openai.ChatCompletionMessageParamUnion, 0, len(in)+1)
	for _, msg := range in {
		param := openai.ChatCompletionMessageParamUnion{}
		switch msg.Role {
		case horizon.RoleUser:
			param.OfUser = &openai.ChatCompletionUserMessageParam{
				Content: openai.ChatCompletionUserMessageParamContentUnion{
					OfString: openai.String(msg.Content),
				},
			}
		case horizon.RoleAssistant:
			param.OfAssistant = &openai.ChatCompletionAssistantMessageParam{
				Content: openai.ChatCompletionAssistantMessageParamContentUnion{
					OfString: openai.String(msg.Content),
				},
			}
		case horizon.RoleSystem:
			param.OfSystem = &openai.ChatCompletionSystemMessageParam{
				Content: openai.ChatCompletionSystemMessageParamContentUnion{
					OfString: openai.String(msg.Content),
				},
			}
		case horizon.RoleTool:
			param.OfTool = &openai.ChatCompletionToolMessageParam{
				Content: openai.ChatCompletionToolMessageParamContentUnion{
					OfString: openai.String(msg.Content),
				},
			}
		case horizon.RoleDeveloper:
			param.OfDeveloper = &openai.ChatCompletionDeveloperMessageParam{
				Content: openai.ChatCompletionDeveloperMessageParamContentUnion{
					OfString: openai.String(msg.Content),
				},
			}
		default:
			return nil, fmt.Errorf("unsupported message role: %s", msg.Role)
		}

		out = append(out, param)
	}

	var parts []openai.ChatCompletionContentPartUnionParam
	if parts, err = chatCompletionsImageParts(attachments); err != nil {
		return nil, err
	}
	if len(parts) > 0 {
		out = append(out, openai.ChatCompletionMessageParamUnion{
			OfUser: &openai.ChatCompletionUserMessageParam{
				Content: openai.ChatCompletionUserMessageParamContentUnion{
					OfArrayOfContentParts: parts,
				},
			},
		})
	}
	return out, nil
}

// chatCompletionsImageParts reads image attachments from on-disk file:// URIs
// and converts the bytes into Chat Completions image_url data URLs.
func chatCompletionsImageParts(attachments []*horizon.Attachment) (parts []openai.ChatCompletionContentPartUnionParam, err error) {
	if len(attachments) == 0 {
		return nil, nil
	}

	parts = make([]openai.ChatCompletionContentPartUnionParam, 0, len(attachments))
	for _, attachment := range attachments {
		if attachment == nil || !attachment.MimeType.IsImage() {
			continue
		}

		var imageURL string
		if imageURL, err = chatCompletionsImageDataURL(attachment); err != nil {
			return nil, err
		}
		parts = append(parts, openai.ImageContentPart(openai.ChatCompletionContentPartImageImageURLParam{
			URL: imageURL,
		}))
	}
	return parts, nil
}

// chatCompletionsImageDataURL reads the attachment bytes from its file:// URI
// and returns a data URL: data:{mime};base64,{data}
func chatCompletionsImageDataURL(attachment *horizon.Attachment) (string, error) {
	data, err := readAttachmentBytes(attachment.URL)
	if err != nil {
		return "", fmt.Errorf("could not load image attachment %q: %w", attachment.Filename, err)
	}

	mimeType := attachment.MimeType.String()
	if mimeType == "" || attachment.MimeType.IsUnknown() {
		mimeType = media.ImagePNG.String()
	}
	return fmt.Sprintf("data:%s;base64,%s", mimeType, base64.StdEncoding.EncodeToString(data)), nil
}

// readAttachmentBytes loads image bytes from a file:// URI as stored on Media.URI.
func readAttachmentBytes(location string) ([]byte, error) {
	location = strings.TrimSpace(location)
	if location == "" {
		return nil, fmt.Errorf("image attachment is missing a location")
	}

	parsed, err := url.Parse(location)
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(parsed.Scheme, "file") {
		return nil, fmt.Errorf("image attachment must be a file:// URI")
	}

	path := parsed.Path
	if parsed.Host != "" && parsed.Host != "localhost" {
		path = parsed.Host + parsed.Path
	}
	if path == "" {
		return nil, fmt.Errorf("image attachment is missing a file path")
	}
	return os.ReadFile(path)
}

// Creates an OpenAI chat completion response format from a Horizon schema. The
// response format can be a nil schema, text/plain, application/json, or
// application/schema+json. A schema is only added to the request if the mime
// type is application/schema+json.
func ChatCompletionsResponseFormat(schema *horizon.Schema) (format openai.ChatCompletionNewParamsResponseFormatUnion, err error) {
	// Image output uses chat completions attachments, not a response_format.
	// If the schema is nil or plain text, return text output format by default.
	if schema != nil && schema.MimeType.IsImage() {
		return format, nil
	}

	if schema == nil || schema.MimeType.IsUnknown() || schema.MimeType == media.TextPlain {
		return openai.ChatCompletionNewParamsResponseFormatUnion{
			OfText: &shared.ResponseFormatTextParam{},
		}, nil
	}

	// Switch on the mime type of the schema
	switch schema.MimeType {
	case media.ApplicationJSON:
		return openai.ChatCompletionNewParamsResponseFormatUnion{
			OfJSONObject: &shared.ResponseFormatJSONObjectParam{},
		}, nil
	case media.ApplicationSchemaJSON:
		format = openai.ChatCompletionNewParamsResponseFormatUnion{
			OfJSONSchema: &shared.ResponseFormatJSONSchemaParam{
				JSONSchema: shared.ResponseFormatJSONSchemaJSONSchemaParam{
					// The name of the response format. Must be a-z, A-Z, 0-9, or contain underscores
					// and dashes, with a maximum length of 64.
					Name: schema.Name,

					// Whether to enable strict schema adherence when generating the output. If set to
					// true, the model will always follow the exact schema defined in the `schema`
					// field. Only a subset of JSON Schema is supported when `strict` is `true`. To
					// learn more, read the
					// [Structured Outputs guide](https://platform.openai.com/docs/guides/structured-outputs).
					Strict: openai.Bool(schema.Strict),

					// A description of what the response format is for, used by the model to determine
					// how to respond in the format.
					Description: openai.String(schema.Description),
				},
			},
		}

		// Resolve and validate the JSON schema, fetching from a remote URI if necessary.
		if format.OfJSONSchema.JSONSchema.Schema, err = schema.JSONSchema(); err != nil {
			return format, err
		}
		return format, nil
	default:
		return format, fmt.Errorf("unsupported output schema mime type: %s", schema.MimeType)
	}
}

// Converts the OpenAI finish reason string to a Horizon output type.
func FinishReasonType(reason string) horizon.OutputType {
	switch reason {
	case "stop", "length":
		return horizon.OutputMessage
	case "tool_calls", "function_call":
		return horizon.OutputToolCall
	case "content_filter":
		return horizon.OutputContentFilter
	default:
		return horizon.OutputUnknown
	}
}
