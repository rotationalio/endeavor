package openai

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
)

var (
	ErrNoImages         = errors.New("no images returned")
	ErrEmptyImagePrompt = errors.New("image generation requires a non-empty prompt")
	ErrImageAttachments = errors.New("image generation does not yet support attachments")
)

// Client for the OpenAI Images API.
type ImagesClient struct {
	client *openai.Client
}

// Creates a new [ImagesClient] from the given client configuration.
func NewImages(conf config.Provider) (ic *ImagesClient, err error) {
	ic = &ImagesClient{}
	if ic.client, err = New(conf); err != nil {
		return nil, err
	}
	return ic, nil
}

// Generate generates an image from the OpenAI images API.
func (ic *ImagesClient) Generate(ctx context.Context, req *horizon.Request) (out *horizon.Response, err error) {
	// Create the request body to send via the OpenAI images API.
	var body openai.ImageGenerateParams
	if body, err = ImagesBody(req); err != nil {
		return nil, err
	}

	// Execute the images API request.
	var resp *openai.ImagesResponse
	if resp, err = ic.client.Images.Generate(ctx, body, option.WithRequestTimeout(config.DefaultTimeout)); err != nil {
		// TODO: handle errors in a standardized way
		return nil, err
	}

	if len(resp.Data) == 0 {
		return nil, ErrNoImages
	}

	// TODO: Better handling of the Usage data, just collecting simple info right now.
	out = &horizon.Response{
		Model: req.Model, // Images responses do not include a model field.
		Usage: horizon.Usage{
			InputTokens:  resp.Usage.InputTokens,
			OutputTokens: resp.Usage.OutputTokens,
			TotalTokens:  resp.Usage.TotalTokens,
		},
		Created: time.Unix(resp.Created, 0),
		Meta:    make(map[string]any),
	}

	// Include API cost if provided
	// TODO: The OpenAI Go SDK isn't properly reporting fields as valid, so we have to
	// do the valid checking manually.
	if cost, ok := resp.Usage.JSON.ExtraFields["cost"]; ok && cost.Raw() != "" {
		if out.Usage.APICost, err = strconv.ParseFloat(cost.Raw(), 64); err != nil {
			return nil, err
		}
	}

	// Update the metadata of the response.
	out.Meta.PutString("background", resp.Background)
	out.Meta.PutString("output_format", resp.OutputFormat)
	out.Meta.PutString("quality", resp.Quality)
	out.Meta.PutString("size", resp.Size)

	mimeType := imageOutputMimeType(string(resp.OutputFormat))
	filename := imageFilename(mimeType)

	for i, image := range resp.Data {
		attachment := &horizon.Attachment{
			MimeType: mimeType,
			Filename: filename,
		}
		switch {
		case image.B64JSON != "":
			attachment.URL = "data:" + mimeType.String() + ";base64," + image.B64JSON
		case image.URL != "":
			attachment.URL = image.URL
		default:
			return nil, ErrNoImages
		}
		out.Attachments = append(out.Attachments, attachment)

		msg := horizon.Output{
			Role:    horizon.RoleAssistant, // Always assistant role for image generations.
			Type:    horizon.OutputImageGeneration,
			Content: image.RevisedPrompt,
			Meta:    make(horizon.Meta),
		}
		msg.Meta["index"] = i
		msg.Meta.PutString("revised_prompt", image.RevisedPrompt)
		out.Output = append(out.Output, msg)
	}

	return out, nil
}

// Create a openai.ImageGenerateParams body from a horizon.Request.
//
// Handling notes follow.
//
// - N: always set to 1 because in an Endeavor context, we only ever want a single generation.
// - ResponseFormat: always b64_json so generated images can be stored as attachments.
// - User: deprecated, and so unused in Endeavor
// - PartialImages: currently unused in Endeavor (Endeavor does not use streaming)
// - OutputSchema: unused; the Images API returns image bytes, not structured text
// - Attachments: currently unused; image-to-image edits are a separate API
//
// NOTE: we have to keep this function up to date with any OpenAI API changes.
func ImagesBody(req *horizon.Request) (body openai.ImageGenerateParams, err error) {
	body = openai.ImageGenerateParams{
		Model:          openai.ImageModel(req.Model),
		N:              openai.Int(1), // In an Endeavor context, we only ever want a single generation.
		ResponseFormat: openai.ImageGenerateParamsResponseFormatB64JSON,
	}

	if body.Prompt, err = ImagesMessages(req.Input, req.Attachments); err != nil {
		return body, err
	}

	// If there are no parameters on the request, return the body as is.
	if req.Params == nil || req.Params.Len() == 0 {
		return body, nil
	}

	// Handle all of the parameters on the request.
	if size, ok := req.Params.Size(); ok {
		body.Size = openai.ImageGenerateParamsSize(size)
	}

	if quality, ok := req.Params.Quality(); ok {
		body.Quality = openai.ImageGenerateParamsQuality(quality)
	}

	if style, ok := req.Params.Style(); ok {
		body.Style = openai.ImageGenerateParamsStyle(style)
	}

	if background, ok := req.Params.Background(); ok {
		body.Background = openai.ImageGenerateParamsBackground(background)
	}

	if outputFormat, ok := req.Params.OutputFormat(); ok {
		body.OutputFormat = openai.ImageGenerateParamsOutputFormat(outputFormat)
	}

	if moderation, ok := req.Params.Moderation(); ok {
		body.Moderation = openai.ImageGenerateParamsModeration(moderation)
	}

	if outputCompression, ok := req.Params.OutputCompression(); ok {
		body.OutputCompression = openai.Int(outputCompression)
	}

	return body, nil
}

// Creates an OpenAI Images prompt from a list of Horizon messages.
//
// NOTE: tool and function roles are not supported for dedicated image generation.
func ImagesMessages(in []horizon.Message, attachments []*horizon.Attachment) (prompt string, err error) {
	if err = ImagesAttachments(attachments); err != nil {
		return "", err
	}

	parts := make([]string, 0, len(in))
	for _, msg := range in {
		switch msg.Role {
		case horizon.RoleUser, horizon.RoleSystem, horizon.RoleDeveloper:
			if content := strings.TrimSpace(msg.Content); content != "" {
				parts = append(parts, content)
			}
		case horizon.RoleAssistant:
			// Assistant history is unused for dedicated image generation.
			continue
		default:
			return "", fmt.Errorf("unsupported message role: %s", msg.Role)
		}
	}

	prompt = strings.Join(parts, "\n\n")
	if strings.TrimSpace(prompt) == "" {
		return "", ErrEmptyImagePrompt
	}
	return prompt, nil
}

// Convert Horizon attachments to OpenAI Images request inputs.
// Image-to-image edits use a separate API and are not yet supported.
func ImagesAttachments(attachments []*horizon.Attachment) error {
	if len(attachments) > 0 {
		return ErrImageAttachments
	}
	return nil
}

// Converts an Images API output format to a Horizon media type.
func imageOutputMimeType(format string) media.Type {
	switch strings.ToLower(format) {
	case "jpeg", "jpg":
		return media.ImageJPEG
	case "webp":
		return media.ImageWebP
	default:
		return media.ImagePNG
	}
}

func imageFilename(mimeType media.Type) string {
	switch mimeType {
	case media.ImageJPEG:
		return "generated.jpg"
	case media.ImageWebP:
		return "generated.webp"
	default:
		return "generated.png"
	}
}
