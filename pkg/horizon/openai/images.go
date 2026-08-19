package openai

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/openai/openai-go/v3"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
)

// imageOutput is the shared wire shape for generated images. Chat Completions
// typically returns message.images as image_url parts; POST /api/v1/images
// returns data[] with b64_json and an optional media_type.
type imageOutput struct {
	Type      string `json:"type"`
	B64JSON   string `json:"b64_json"`
	MediaType string `json:"media_type"`
	URL       string `json:"url"`
	ImageURL  *struct {
		URL string `json:"url"`
	} `json:"image_url"`
}

// ParseImageList converts a JSON array of generated images into Horizon
// attachments. It accepts both Chat Completions image parts and Images API
// data items. Each attachment URL is a data:{mime};base64,{data} value.
func ParseImageList(data []byte) ([]*horizon.Attachment, error) {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" || trimmed == "null" {
		return nil, nil
	}

	var items []imageOutput
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("could not parse image list: %w", err)
	}

	out := make([]*horizon.Attachment, 0, len(items))
	for i, item := range items {
		attachment, err := imageOutputAttachment(item, i)
		if err != nil {
			return nil, err
		}
		if attachment != nil {
			out = append(out, attachment)
		}
	}
	return out, nil
}

func chatCompletionImageAttachments(msg openai.ChatCompletionMessage) ([]*horizon.Attachment, error) {
	if field, ok := msg.JSON.ExtraFields["images"]; ok {
		raw := strings.TrimSpace(field.Raw())
		if raw != "" && raw != "null" {
			images, err := ParseImageList([]byte(raw))
			if err != nil {
				return nil, err
			}
			if len(images) > 0 {
				return images, nil
			}
		}
	}

	if raw := strings.TrimSpace(msg.RawJSON()); raw != "" {
		var envelope struct {
			Images json.RawMessage `json:"images"`
		}
		if err := json.Unmarshal([]byte(raw), &envelope); err == nil && len(envelope.Images) > 0 && string(envelope.Images) != "null" {
			images, err := ParseImageList(envelope.Images)
			if err != nil {
				return nil, err
			}
			if len(images) > 0 {
				return images, nil
			}
		}
	}

	if att := attachmentFromEmbeddedDataURL(msg.Content); att != nil {
		return []*horizon.Attachment{att}, nil
	}
	return nil, nil
}

func imageOutputAttachment(item imageOutput, index int) (*horizon.Attachment, error) {
	switch {
	case item.ImageURL != nil && item.ImageURL.URL != "":
		return attachmentFromDataURL(item.ImageURL.URL, item.MediaType, index)
	case item.B64JSON != "":
		mimeType := parseImageMime(item.MediaType)
		return &horizon.Attachment{
			MimeType: mimeType,
			Filename: imageFilename(mimeType, index),
			URL:      fmt.Sprintf("data:%s;base64,%s", mimeType.String(), item.B64JSON),
		}, nil
	case item.URL != "":
		return attachmentFromDataURL(item.URL, item.MediaType, index)
	default:
		return nil, nil
	}
}

func attachmentFromEmbeddedDataURL(content string) *horizon.Attachment {
	idx := strings.Index(content, "data:image/")
	if idx < 0 {
		return nil
	}
	raw := content[idx:]
	if end := strings.IndexAny(raw, " \t\n\r\"')>`"); end > 0 {
		raw = raw[:end]
	}
	att, err := attachmentFromDataURL(raw, "", 0)
	if err != nil {
		return nil
	}
	return att
}

func attachmentFromDataURL(raw, mediaType string, index int) (*horizon.Attachment, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}

	mimeType := parseImageMime(mediaType)
	if strings.HasPrefix(raw, "data:") {
		if parsed := mimeFromDataURL(raw); !parsed.IsUnknown() {
			mimeType = parsed
		}
		return &horizon.Attachment{
			MimeType: mimeType,
			Filename: imageFilename(mimeType, index),
			URL:      raw,
		}, nil
	}

	return &horizon.Attachment{
		MimeType: mimeType,
		Filename: imageFilename(mimeType, index),
		URL:      fmt.Sprintf("data:%s;base64,%s", mimeType.String(), raw),
	}, nil
}

func parseImageMime(value string) media.Type {
	value = strings.TrimSpace(value)
	if value == "" {
		return media.ImagePNG
	}
	parsed, err := media.ParseMimeType(value)
	if err != nil || parsed.IsUnknown() {
		return media.ImagePNG
	}
	return parsed
}

func mimeFromDataURL(dataURL string) media.Type {
	payload := strings.TrimPrefix(dataURL, "data:")
	header, _, ok := strings.Cut(payload, ",")
	if !ok {
		return media.UnknownMediaType
	}
	mimeType, _, _ := strings.Cut(header, ";")
	return parseImageMime(mimeType)
}

func imageFilename(mimeType media.Type, index int) string {
	ext := mimeType.Sub()
	switch ext {
	case "jpeg":
		ext = "jpg"
	case "svg+xml":
		ext = "svg"
	case "", "*":
		ext = "png"
	}
	return fmt.Sprintf("image-%d.%s", index, ext)
}
