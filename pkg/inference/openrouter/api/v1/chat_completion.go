package api

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"

	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/rlog"
)

//=============================================================================
// Encode Chat Completion JSON (to openrouter API shape)
//=============================================================================

// BuildChatCompletionJSON builds the JSON body for POST /chat/completions.
func BuildChatCompletionJSON(model string, messages []*ai.ChatMessage, opts *ai.Options) ([]byte, error) {
	var (
		msgs []map[string]any
		err  error
	)

	if opts == nil {
		opts = &ai.Options{}
	}

	body := make(map[string]any)
	body["model"] = model

	if msgs, err = encodeChatMessagesForJSON(messages); err != nil {
		return nil, err
	}
	body["messages"] = msgs

	if opts.ReturnUsage() {
		body["usage"] = map[string]any{"include": true}
	}

	if tools := opts.Tools(); len(tools) > 0 {
		body["tools"] = tools
	}

	if mods := opts.OutputModalities(); len(mods) > 0 {
		modalityStrings := make([]string, len(mods))
		for i, m := range mods {
			modalityStrings[i] = string(m)
		}
		body["modalities"] = modalityStrings
	}

	if raw := opts.ImageConfigJSON(); len(raw) > 0 {
		var v any
		if err = json.Unmarshal(raw, &v); err != nil {
			return nil, fmt.Errorf("image_config: %w", err)
		}
		body["image_config"] = v
	}

	// Params override any other fields in the body.
	maps.Copy(body, opts.Params())

	return json.Marshal(body)
}

// encodeChatMessagesForJSON converts each ChatMessage to a provider message map.
func encodeChatMessagesForJSON(messages []*ai.ChatMessage) (out []map[string]any, err error) {
	for _, m := range messages {
		if m == nil {
			continue
		}

		wmsg := map[string]any{"role": m.Role.String()}

		if m.ToolCallID != "" {
			wmsg["tool_call_id"] = m.ToolCallID
		}

		if len(m.ToolCalls) > 0 {
			wmsg["tool_calls"] = m.ToolCalls
		}

		if wmsg["content"], err = encodeMessageContentForJSON(m); err != nil {
			return nil, err
		}

		out = append(out, wmsg)
	}
	return out, nil
}

// encodeMessageContentForJSON returns either a string or an array of content part objects.
func encodeMessageContentForJSON(m *ai.ChatMessage) (any, error) {
	// Simple messages: single text blob, no multimodal array.
	if len(m.Parts) == 0 {
		return m.Content, nil
	}

	// Multimodal: content is a heterogeneous JSON array; each element has its own "type".
	arr := make([]map[string]any, 0, len(m.Parts))
	for i := range m.Parts {
		var (
			v   map[string]any
			err error
		)
		if v, err = encodeContentPartForJSON(&m.Parts[i]); err != nil {
			return nil, err
		}
		arr = append(arr, v)
	}
	return arr, nil
}

// encodeContentPartForJSON maps one ContentPart to a JSON object.
func encodeContentPartForJSON(p *ai.ContentPart) (map[string]any, error) {
	if p == nil {
		return nil, fmt.Errorf("nil content part")
	}

	switch p.Kind {
	case ai.PartKindText:
		return encodeTextContentPartForJSON(p.Text), nil
	case ai.PartKindImageURL:
		return encodeImageURLContentPartForJSON(p.Image)
	case ai.PartKindInputAudio:
		return encodeInputAudioContentPartForJSON(p.Audio)
	case ai.PartKindFile:
		return encodeFileContentPartForJSON(p.File)
	case ai.PartKindVideoURL:
		return encodeVideoURLContentPartForJSON(p.Video)
	default:
		return nil, fmt.Errorf("unknown content part kind %q", p.Kind)
	}
}

// encodeTextContentPartForJSON builds a JSON object for a text content part.
func encodeTextContentPartForJSON(text string) map[string]any {
	return map[string]any{"type": ai.PartKindText, "text": text}
}

// encodeImageURLContentPartForJSON builds a JSON object for an image URL content part.
func encodeImageURLContentPartForJSON(image *ai.ImageContent) (map[string]any, error) {
	if image == nil || image.URL == "" {
		return nil, fmt.Errorf("image_url part requires Image.URL")
	}
	img := map[string]any{"url": image.URL}
	if image.Detail != "" {
		img["detail"] = image.Detail
	}
	return map[string]any{"type": ai.PartKindImageURL, "image_url": img}, nil
}

// encodeInputAudioContentPartForJSON builds a JSON object for an input audio content part.
func encodeInputAudioContentPartForJSON(audio *ai.AudioContent) (map[string]any, error) {
	if audio == nil || audio.Data == "" || audio.Format == "" {
		return nil, fmt.Errorf("input_audio part requires Data and Format")
	}
	return map[string]any{
		"type": ai.PartKindInputAudio,
		"input_audio": map[string]any{
			"data":   audio.Data,
			"format": audio.Format,
		},
	}, nil
}

// encodeFileContentPartForJSON builds a JSON object for a file content part.
func encodeFileContentPartForJSON(file *ai.FileContent) (map[string]any, error) {
	if file == nil {
		return nil, fmt.Errorf("file part requires File")
	}
	f := make(map[string]any)
	switch {
	case file.DataURL != "":
		f["file_data"] = file.DataURL
	case file.URL != "":
		f["file_data"] = file.URL
	}
	if file.FileID != "" {
		f["file_id"] = file.FileID
	}
	if file.Filename != "" {
		f["filename"] = file.Filename
	}
	return map[string]any{"type": ai.PartKindFile, "file": f}, nil
}

// encodeVideoURLContentPartForJSON builds a JSON object for a video URL content part.
func encodeVideoURLContentPartForJSON(video *ai.VideoContent) (map[string]any, error) {
	if video == nil || video.URL == "" {
		return nil, fmt.Errorf("video_url part requires URL")
	}
	return map[string]any{
		"type":      ai.PartKindVideoURL,
		"video_url": map[string]any{"url": video.URL},
	}, nil
}

//=============================================================================
// Decode Chat Completion JSON (from openrouter API shape)
//=============================================================================

type chatCompletionPayload struct {
	ID      string              `json:"id"`
	Model   string              `json:"model"`
	Choices []chatChoicePayload `json:"choices"`
	Usage   json.RawMessage     `json:"usage"`
}

type chatChoicePayload struct {
	FinishReason       string `json:"finish_reason"`
	NativeFinishReason string `json:"native_finish_reason"`
	Message            struct {
		Role      string          `json:"role"`
		Content   json.RawMessage `json:"content"`
		Refusal   string          `json:"refusal"`
		ToolCalls json.RawMessage `json:"tool_calls"`
	} `json:"message"`
}

type chatUsageScalars struct {
	PromptTokens     int     `json:"prompt_tokens"`
	CompletionTokens int     `json:"completion_tokens"`
	TotalTokens      int     `json:"total_tokens"`
	Cost             float64 `json:"cost"`
}

// ParseChatCompletionResponse unmarshals provider JSON into [ai.ChatResponse]. Pass the same
// context as the outbound HTTP span (e.g. from [OpenRouterV1.ChatComplete]) so logs and span
// events from decode paths correlate with the request trace.
func ParseChatCompletionResponse(ctx context.Context, data []byte) (*ai.ChatResponse, error) {
	var (
		w   chatCompletionPayload
		err error
	)

	if err = json.Unmarshal(data, &w); err != nil {
		return nil, err
	}

	out := &ai.ChatResponse{
		ID:    w.ID,
		Model: w.Model,
	}

	if len(w.Usage) > 0 {
		out.Usage.Extra = append(json.RawMessage(nil), w.Usage...)

		// If the object shape matches, populate typed fields; otherwise Extra alone is enough.
		var u chatUsageScalars
		if err := json.Unmarshal(w.Usage, &u); err == nil {
			out.Usage.InputTokens = int64(u.PromptTokens)
			out.Usage.OutputTokens = int64(u.CompletionTokens)
			out.Usage.TotalTokens = int64(u.TotalTokens)
			out.Usage.APICost = u.Cost
			// TODO: compute out.Usage.EnergyCost (kWh)
		}
	}

	for i := range w.Choices {
		c := w.Choices[i]
		var msg ai.ChatMessage
		if msg, err = decodeChatChoiceMessage(ctx, c.Message.Role, c.Message.Content, c.Message.Refusal, c.Message.ToolCalls); err != nil {
			return nil, err
		}
		out.Choices = append(out.Choices, ai.ChatChoice{
			Message:            msg,
			FinishReason:       c.FinishReason,
			NativeFinishReason: c.NativeFinishReason,
		})
	}

	return out, nil
}

// decodeChatChoiceMessage builds [ai.ChatMessage] from one choice's message fields.
func decodeChatChoiceMessage(ctx context.Context, roleStr string, content json.RawMessage, refusal string, toolCalls json.RawMessage) (ai.ChatMessage, error) {
	var (
		role horizon.Role
		err  error
	)

	if role, err = horizon.ParseRole(roleStr); err != nil {
		// Bad role should not fail the whole response.
		role = horizon.RoleUnknown
	}
	msg := ai.ChatMessage{Role: role, Refusal: refusal}

	if len(toolCalls) > 0 && string(toolCalls) != "null" {
		_ = json.Unmarshal(toolCalls, &msg.ToolCalls)
	}

	if len(content) == 0 || string(content) == "null" {
		return msg, nil
	}

	// Try JSON string (typical text completion).
	var s string
	if err := json.Unmarshal(content, &s); err == nil {
		msg.Content = s
		return msg, nil
	}

	// Try JSON array of multimodal parts; each item is decoded by type.
	var rawParts []json.RawMessage
	if err := json.Unmarshal(content, &rawParts); err != nil {
		msg.Content = string(content)
		return msg, nil
	}

	for _, rp := range rawParts {
		var part ai.ContentPart
		if part, err = decodeAssistantContentPart(rp); err != nil {
			// Unknown or malformed part: keep going so other parts still apply.
			rlog.WarnAttrs(ctx, "unknown or malformed content part",
				slog.String("role", roleStr),
				slog.String("error", err.Error()),
				slog.Int("content_len", len(content)),
			)
			teltrace.AddSpanEvent(ctx, "openrouter.decode.skipped_content_part",
				attrs.String("role", roleStr),
				attrs.String("decode.error", err.Error()),
				attrs.Int("content.len", len(content)),
			)
			continue
		}
		msg.Parts = append(msg.Parts, part)
	}

	if len(msg.Parts) == 0 {
		// Not a string, not a decodable parts array — keep raw bytes as Content.
		msg.Content = string(content)
	}

	return msg, nil
}

// decodeAssistantContentPart decodes one element of a multimodal content array.
func decodeAssistantContentPart(raw json.RawMessage) (ai.ContentPart, error) {
	var (
		probe struct {
			Type string `json:"type"`
		}
		err error
	)
	if err = json.Unmarshal(raw, &probe); err != nil {
		return ai.ContentPart{}, err
	}
	switch ai.ContentPartKind(probe.Type) {
	case ai.PartKindText:
		return decodeAssistantTextContentPart(raw)
	case ai.PartKindImageURL:
		return decodeAssistantImageURLContentPart(raw)
	case ai.PartKindInputAudio:
		return decodeAssistantInputAudioContentPart(raw)
	case ai.PartKindFile:
		return decodeAssistantFileContentPart(raw)
	case ai.PartKindVideoURL:
		return decodeAssistantVideoURLContentPart(raw)
	default:
		return ai.ContentPart{}, fmt.Errorf("unknown part type %q", probe.Type)
	}
}

// decodeAssistantTextContentPart decodes a text content part.
func decodeAssistantTextContentPart(raw json.RawMessage) (ai.ContentPart, error) {
	var (
		v struct {
			Text string `json:"text"`
		}
		err error
	)
	if err = json.Unmarshal(raw, &v); err != nil {
		return ai.ContentPart{}, err
	}
	return ai.ContentPart{Kind: ai.PartKindText, Text: v.Text}, nil
}

// decodeAssistantImageURLContentPart decodes an image URL content part.
func decodeAssistantImageURLContentPart(raw json.RawMessage) (ai.ContentPart, error) {
	var (
		v struct {
			ImageURL struct {
				URL    string `json:"url"`
				Detail string `json:"detail"`
			} `json:"image_url"`
		}
		err error
	)
	if err = json.Unmarshal(raw, &v); err != nil {
		return ai.ContentPart{}, err
	}
	return ai.ContentPart{
		Kind:  ai.PartKindImageURL,
		Image: &ai.ImageContent{URL: v.ImageURL.URL, Detail: v.ImageURL.Detail},
	}, nil
}

// decodeAssistantInputAudioContentPart decodes an input audio content part.
func decodeAssistantInputAudioContentPart(raw json.RawMessage) (ai.ContentPart, error) {
	var (
		v struct {
			InputAudio struct {
				Data   string `json:"data"`
				Format string `json:"format"`
			} `json:"input_audio"`
		}
		err error
	)
	if err = json.Unmarshal(raw, &v); err != nil {
		return ai.ContentPart{}, err
	}
	return ai.ContentPart{
		Kind:  ai.PartKindInputAudio,
		Audio: &ai.AudioContent{Data: v.InputAudio.Data, Format: v.InputAudio.Format},
	}, nil
}

// decodeAssistantFileContentPart decodes a file content part.
func decodeAssistantFileContentPart(raw json.RawMessage) (ai.ContentPart, error) {
	var (
		v struct {
			File struct {
				FileData string `json:"file_data"`
				FileID   string `json:"file_id"`
				Filename string `json:"filename"`
			} `json:"file"`
		}
		err error
	)
	if err = json.Unmarshal(raw, &v); err != nil {
		return ai.ContentPart{}, err
	}
	f := &ai.FileContent{
		DataURL:  v.File.FileData,
		FileID:   v.File.FileID,
		Filename: v.File.Filename,
	}
	return ai.ContentPart{Kind: ai.PartKindFile, File: f}, nil
}

// decodeAssistantVideoURLContentPart decodes a video URL content part.
func decodeAssistantVideoURLContentPart(raw json.RawMessage) (ai.ContentPart, error) {
	var (
		v struct {
			VideoURL struct {
				URL string `json:"url"`
			} `json:"video_url"`
		}
		err error
	)
	if err = json.Unmarshal(raw, &v); err != nil {
		return ai.ContentPart{}, err
	}
	return ai.ContentPart{
		Kind:  ai.PartKindVideoURL,
		Video: &ai.VideoContent{URL: v.VideoURL.URL},
	}, nil
}
