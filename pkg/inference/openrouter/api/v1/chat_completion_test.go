package api_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/inference/openrouter/api/v1"
)

//===========================================================================
// chat_completion.go — BuildChatCompletionJSON / ParseChatCompletionResponse
//
// Tests below cover request JSON construction and response parsing without network I/O.
// Shared helpers ([multimodalUserFixture], [assertMultimodalChatCompletionRequestJSON], [primaryText])
// also back [client_test] and the opt-in integration tests in integration_test.go.
//===========================================================================

//===========================================================================
// BuildChatCompletionJSON — request body shape and validation
//===========================================================================

// TestBuildChatCompletionJSON_WithTools ensures tool definitions from ai.WithTools reach the POST
// body and that ai.ParseOptions does not alias caller *Tool pointers (deep copy).
func TestBuildChatCompletionJSON_WithTools(t *testing.T) {
	paramRaw, err := os.ReadFile("testdata/tool_function_parameters.json")
	require.NoError(t, err)
	tools := []*ai.Tool{{
		Type: "function",
		Function: ai.ToolFunction{
			Name:        "get_weather",
			Description: "Weather lookup",
			Parameters:  json.RawMessage(bytes.TrimSpace(paramRaw)),
		},
	}}

	// Options: tools are cloned; adapter must read independent *Tool values.
	opts, err := ai.ParseOptions(ai.WithTools(tools))
	require.NoError(t, err)
	require.NotSame(t, tools[0], opts.Tools()[0], "ParseOptions deep-copies tool definitions")

	// Request JSON: top-level "tools" array present for OpenAI-style tool calling.
	body, err := api.BuildChatCompletionJSON("my-model", []*ai.ChatMessage{
		{Role: enum.RoleTypeUser, Content: "hi"},
	}, opts)
	require.NoError(t, err)

	var top map[string]any
	require.NoError(t, json.Unmarshal(body, &top))
	require.Contains(t, top, "tools")
	rawTools, ok := top["tools"].([]any)
	require.True(t, ok, "tools should be a JSON array")
	require.Len(t, rawTools, 1)
}

// TestBuildChatCompletionJSON_ReturnUsage checks that [ai.ReturnUsage] emits usage.include in the JSON
// so the remote API includes token/cost fields in the completion response.
func TestBuildChatCompletionJSON_ReturnUsage(t *testing.T) {
	opts, err := ai.ParseOptions(ai.ReturnUsage())
	require.NoError(t, err)

	// Plain string message is enough; usage flags are independent of multimodal Parts.
	body, err := api.BuildChatCompletionJSON("m", []*ai.ChatMessage{
		{Role: enum.RoleTypeUser, Content: "x"},
	}, opts)
	require.NoError(t, err)

	var top map[string]any
	require.NoError(t, json.Unmarshal(body, &top))
	require.Contains(t, top, "usage")
	usage, ok := top["usage"].(map[string]any)
	require.True(t, ok)
	require.Contains(t, usage, "include")
	require.Equal(t, true, usage["include"])
}

// TestBuildChatCompletionJSON_EncodeValidationErrors documents every encode-time failure for user
// message parts ([encodeContentPartForJSON]) and invalid [ai.WithImageConfigJSON] in
// [api.BuildChatCompletionJSON]. Successful multimodal wire shapes live in [TestBuildChatCompletionJSON_Multimodal].
func TestBuildChatCompletionJSON_EncodeValidationErrors(t *testing.T) {
	opts, err := ai.ParseOptions()
	require.NoError(t, err)

	// --- image_url ---
	t.Run("image_url_requires_url", func(t *testing.T) {
		_, err := api.BuildChatCompletionJSON("m", []*ai.ChatMessage{{
			Role: enum.RoleTypeUser,
			Parts: []ai.ContentPart{
				{Kind: ai.PartKindImageURL, Image: &ai.ImageContent{URL: ""}},
			},
		}}, opts)
		require.Error(t, err)
		require.Contains(t, err.Error(), "image_url")
	})

	t.Run("image_url_requires_image", func(t *testing.T) {
		_, err := api.BuildChatCompletionJSON("m", []*ai.ChatMessage{{
			Role:  enum.RoleTypeUser,
			Parts: []ai.ContentPart{{Kind: ai.PartKindImageURL, Image: nil}},
		}}, opts)
		require.Error(t, err)
		require.Contains(t, err.Error(), "image_url")
	})

	// --- input_audio ---
	t.Run("input_audio_requires_data", func(t *testing.T) {
		_, err := api.BuildChatCompletionJSON("m", []*ai.ChatMessage{{
			Role: enum.RoleTypeUser,
			Parts: []ai.ContentPart{
				{Kind: ai.PartKindInputAudio, Audio: &ai.AudioContent{Data: "", Format: "wav"}},
			},
		}}, opts)
		require.Error(t, err)
		require.Contains(t, err.Error(), "input_audio")
	})

	t.Run("input_audio_requires_format", func(t *testing.T) {
		_, err := api.BuildChatCompletionJSON("m", []*ai.ChatMessage{{
			Role: enum.RoleTypeUser,
			Parts: []ai.ContentPart{
				{Kind: ai.PartKindInputAudio, Audio: &ai.AudioContent{Data: "Ym9n", Format: ""}},
			},
		}}, opts)
		require.Error(t, err)
		require.Contains(t, err.Error(), "input_audio")
	})

	t.Run("input_audio_requires_audio", func(t *testing.T) {
		_, err := api.BuildChatCompletionJSON("m", []*ai.ChatMessage{{
			Role:  enum.RoleTypeUser,
			Parts: []ai.ContentPart{{Kind: ai.PartKindInputAudio, Audio: nil}},
		}}, opts)
		require.Error(t, err)
		require.Contains(t, err.Error(), "input_audio")
	})

	// --- file (nil pointer only; empty File fields are a separate wire-shape case in multimodal tests) ---
	t.Run("file_requires_file", func(t *testing.T) {
		_, err := api.BuildChatCompletionJSON("m", []*ai.ChatMessage{{
			Role:  enum.RoleTypeUser,
			Parts: []ai.ContentPart{{Kind: ai.PartKindFile, File: nil}},
		}}, opts)
		require.Error(t, err)
		require.Contains(t, err.Error(), "file")
	})

	// --- video_url ---
	t.Run("video_url_requires_url", func(t *testing.T) {
		_, err := api.BuildChatCompletionJSON("m", []*ai.ChatMessage{{
			Role: enum.RoleTypeUser,
			Parts: []ai.ContentPart{
				{Kind: ai.PartKindVideoURL, Video: &ai.VideoContent{URL: ""}},
			},
		}}, opts)
		require.Error(t, err)
		require.Contains(t, err.Error(), "video_url")
	})

	t.Run("video_url_requires_video", func(t *testing.T) {
		_, err := api.BuildChatCompletionJSON("m", []*ai.ChatMessage{{
			Role:  enum.RoleTypeUser,
			Parts: []ai.ContentPart{{Kind: ai.PartKindVideoURL, Video: nil}},
		}}, opts)
		require.Error(t, err)
		require.Contains(t, err.Error(), "video_url")
	})

	// --- switch default + options merge ---
	t.Run("unknown_part_kind", func(t *testing.T) {
		_, err := api.BuildChatCompletionJSON("m", []*ai.ChatMessage{{
			Role:  enum.RoleTypeUser,
			Parts: []ai.ContentPart{{Kind: ai.ContentPartKind("not_a_kind")}},
		}}, opts)
		require.Error(t, err)
		require.Contains(t, err.Error(), "unknown content part kind")
	})

	t.Run("image_config_invalid_json", func(t *testing.T) {
		// testdata/image_config_truncated.json is a single "{" — same invalid merge path as other malformed blobs.
		trunc, err := os.ReadFile("testdata/image_config_truncated.json")
		require.NoError(t, err)
		badOpts, err := ai.ParseOptions(ai.WithImageConfigJSON(json.RawMessage(trunc)))
		require.NoError(t, err)
		_, err = api.BuildChatCompletionJSON("m", []*ai.ChatMessage{
			{Role: enum.RoleTypeUser, Content: "hi"},
		}, badOpts)
		require.Error(t, err)
		require.Contains(t, err.Error(), "image_config:")
	})

}

// TestBuildChatCompletionJSON_MergeModelParams ensures [ai.WithParams] keys are merged into the
// top-level chat-completions body alongside built-in fields (temperature, max_tokens, etc.).
func TestBuildChatCompletionJSON_MergeModelParams(t *testing.T) {
	// Arbitrary provider keys (e.g. response_mode) must survive merge alongside typed tuning fields.
	opts, err := ai.ParseOptions(ai.WithParams(map[string]any{
		"temperature":   0.7,
		"max_tokens":    100,
		"response_mode": "keep-me",
	}))
	require.NoError(t, err)

	body, err := api.BuildChatCompletionJSON("my-model", []*ai.ChatMessage{
		{Role: enum.RoleTypeUser, Content: "hi"},
	}, opts)
	require.NoError(t, err)

	// Decode as generic JSON so we assert top-level keys exactly as the wire format will carry them.
	var m map[string]any
	require.NoError(t, json.Unmarshal(body, &m))
	require.Contains(t, m, "response_mode")
	require.Equal(t, "keep-me", m["response_mode"])
	require.Contains(t, m, "max_tokens")
	require.Equal(t, float64(100), m["max_tokens"])
	require.Contains(t, m, "temperature")
	require.Equal(t, 0.7, m["temperature"])
}

// TestBuildChatCompletionJSON_Multimodal ensures every user content part kind and the main wire
// variants ([encodeContentPartForJSON]) appear in one messages[].content array, alongside top-level modalities.
func TestBuildChatCompletionJSON_Multimodal(t *testing.T) {
	// Output modalities are a top-level key; message Parts drive messages[].content[] — both must coexist.
	opts, err := ai.ParseOptions(ai.WithOutputModalities([]ai.OutputModality{
		ai.OutputModalityText, ai.OutputModalityImage,
	}))
	require.NoError(t, err)

	body, err := api.BuildChatCompletionJSON("m", []*ai.ChatMessage{multimodalUserFixture()}, opts)
	require.NoError(t, err)
	assertMultimodalChatCompletionRequestJSON(t, body)
}

//===========================================================================
// ParseChatCompletionResponse — assistant payloads and edge cases
//===========================================================================

// TestParseChatCompletionResponse_MultimodalAssistant loads testdata/chat_completion_multimodal.json:
// assistant message.content is a heterogeneous array (text, image_url, input_audio, video_url).
// Asserts normalized [ai.ContentPart] values and usage mapping.
func TestParseChatCompletionResponse_MultimodalAssistant(t *testing.T) {
	raw, err := os.ReadFile("testdata/chat_completion_multimodal.json")
	require.NoError(t, err)

	resp, err := api.ParseChatCompletionResponse(t.Context(), raw)
	require.NoError(t, err)

	// Top-level completion envelope
	require.Equal(t, "mm-1", resp.ID)
	require.Equal(t, "fixture/multimodal", resp.Model)
	require.Len(t, resp.Choices, 1)

	// Multimodal assistant message: Parts[0] is text; remaining entries match fixture order.
	msg := resp.Choices[0].Message
	require.Equal(t, enum.RoleTypeAssistant, msg.Role)
	require.Equal(t, "Here is output.", primaryText(&msg))
	require.Len(t, msg.Parts, 4)
	require.Equal(t, ai.PartKindImageURL, msg.Parts[1].Kind)
	require.NotNil(t, msg.Parts[1].Image)
	require.Equal(t, "https://cdn.example.com/out.png", msg.Parts[1].Image.URL)
	require.Equal(t, ai.PartKindInputAudio, msg.Parts[2].Kind)
	require.NotNil(t, msg.Parts[2].Audio)
	require.Equal(t, ai.PartKindVideoURL, msg.Parts[3].Kind)
	require.NotNil(t, msg.Parts[3].Video)
	require.Equal(t, "https://cdn.example.com/out.mp4", msg.Parts[3].Video.URL)

	// Usage: prompt_tokens → InputTokens; provider-only keys (e.g. cost) stay in Extra.
	require.Equal(t, int64(10), resp.Usage.InputTokens)
	require.NotEmpty(t, resp.Usage.Extra)
}

// TestParseChatCompletionResponse_ToolCalls loads testdata/chat_completion_tool_calls.json and ensures
// assistant message.tool_calls unmarshals into [ai.ChatMessage.ToolCalls] for downstream tool execution.
func TestParseChatCompletionResponse_ToolCalls(t *testing.T) {
	raw, err := os.ReadFile("testdata/chat_completion_tool_calls.json")
	require.NoError(t, err)

	resp, err := api.ParseChatCompletionResponse(t.Context(), raw)
	require.NoError(t, err)
	msg := resp.Choices[0].Message
	// One function call with id, type, name, and JSON arguments string.
	require.Len(t, msg.ToolCalls, 1)
	require.Equal(t, "call_1", msg.ToolCalls[0].ID)
	require.Equal(t, "function", msg.ToolCalls[0].Type)
	require.Equal(t, "get_weather", msg.ToolCalls[0].Function.Name)
	require.Equal(t, `{"q":"nyc"}`, msg.ToolCalls[0].Function.Arguments)
}

// TestParseChatCompletionResponse_Refusal loads testdata/chat_completion_refusal.json and maps
// message.refusal into [ai.ChatMessage.Refusal] when the model declines without normal assistant text.
func TestParseChatCompletionResponse_Refusal(t *testing.T) {
	raw, err := os.ReadFile("testdata/chat_completion_refusal.json")
	require.NoError(t, err)

	resp, err := api.ParseChatCompletionResponse(t.Context(), raw)
	require.NoError(t, err)
	require.Equal(t, "I cannot help with that.", resp.Choices[0].Message.Refusal)
}

// TestParseChatCompletionResponse_SkipsMalformedContentParts loads testdata/chat_completion_skips_malformed_content.json
// and documents lenient parsing: unknown content array element types are skipped (with logging in production)
// while valid parts are still decoded.
func TestParseChatCompletionResponse_SkipsMalformedContentParts(t *testing.T) {
	raw, err := os.ReadFile("testdata/chat_completion_skips_malformed_content.json")
	require.NoError(t, err)

	// Unknown "type" values fail decodeAssistantContentPart; the content-array loop skips them and keeps later elements.
	resp, err := api.ParseChatCompletionResponse(t.Context(), raw)
	require.NoError(t, err)
	parts := resp.Choices[0].Message.Parts
	// Only the text part survives; "unknown_future_type" is not a known assistant part kind.
	require.Len(t, parts, 1)
	require.Equal(t, ai.PartKindText, parts[0].Kind)
	require.Equal(t, "kept", parts[0].Text)
}

//===========================================================================
// Shared helpers (used by client_test, chat_completion_test, integration_test)
//===========================================================================

// userMessageContentPart returns messages[0].content[partIdx] as a JSON object map (BuildChatCompletionJSON body).
func userMessageContentPart(t *testing.T, body []byte, partIdx int) map[string]any {
	t.Helper()
	var top map[string]any
	require.NoError(t, json.Unmarshal(body, &top))
	require.Contains(t, top, "messages")
	msgs, ok := top["messages"].([]any)
	require.True(t, ok)
	require.NotEmpty(t, msgs)
	m0, ok := msgs[0].(map[string]any)
	require.True(t, ok)
	require.Contains(t, m0, "content")
	parts, ok := m0["content"].([]any)
	require.True(t, ok)
	require.Greater(t, len(parts), partIdx)
	p, ok := parts[partIdx].(map[string]any)
	require.True(t, ok)
	return p
}

// multimodalUserFixture builds one user turn covering all part kinds and the main encode branches
// (image detail omission, data URL image, file URL vs data URL vs file_id, audio format, video_url).
// Shared by client and chat_completion tests.
func multimodalUserFixture() *ai.ChatMessage {
	dataImageURL := "data:image/png;base64,QQ=="
	paperURL := "https://example.com/paper.pdf"
	fileDataPrefer := "data:application/pdf;base64,QQ=="
	return &ai.ChatMessage{
		Role: enum.RoleTypeUser,
		Parts: []ai.ContentPart{
			// text: non-empty and empty (wire still emits a text object)
			{Kind: ai.PartKindText, Text: "describe"},
			{Kind: ai.PartKindText, Text: ""},
			// image_url: with detail, without detail (omits "detail" key), data URL in url field
			{Kind: ai.PartKindImageURL, Image: &ai.ImageContent{URL: "https://example.com/x.png", Detail: "low"}},
			{Kind: ai.PartKindImageURL, Image: &ai.ImageContent{URL: "https://example.com/p.png", Detail: ""}},
			{Kind: ai.PartKindImageURL, Image: &ai.ImageContent{URL: dataImageURL}},
			// file: data URL; HTTPS URL as file_data; DataURL wins when both set; file_id-only; data + file_id
			{Kind: ai.PartKindFile, File: &ai.FileContent{DataURL: "data:application/pdf;base64,AAA", Filename: "a.pdf"}},
			{Kind: ai.PartKindFile, File: &ai.FileContent{URL: paperURL, Filename: "paper.pdf"}},
			{Kind: ai.PartKindFile, File: &ai.FileContent{
				DataURL: fileDataPrefer,
				URL:     "https://example.com/ignored.pdf",
			}},
			{Kind: ai.PartKindFile, File: &ai.FileContent{FileID: "file-abc123", Filename: "remote.pdf"}},
			{Kind: ai.PartKindFile, File: &ai.FileContent{
				DataURL:  fileDataPrefer,
				FileID:   "file-xyz",
				Filename: "both.pdf",
			}},
			// input_audio: two format strings (same wire shape)
			{Kind: ai.PartKindInputAudio, Audio: &ai.AudioContent{Data: "Ym9n", Format: "wav"}},
			{Kind: ai.PartKindInputAudio, Audio: &ai.AudioContent{Data: "Ym9n", Format: "mp3"}},
			{Kind: ai.PartKindVideoURL, Video: &ai.VideoContent{URL: "https://cdn.example.com/clip.mp4"}},
		},
	}
}

// assertMultimodalChatCompletionRequestJSON decodes a chat-completions request body and checks the
// structure produced when combining [multimodalUserFixture] with text+image output modalities.
// Duplicates the index layout of [multimodalUserFixture] so drift between fixture and assertions is obvious.
//
// What this validates (maps to [encodeContentPartForJSON] / BuildChatCompletionJSON):
//   - Top-level request shape: messages[], and modalities[] beside (not inside) messages.
//   - One user message whose content[] length matches the fixture (13 parts).
//   - Each part: correct "type", required keys present before reads, nested objects are maps.
//   - Branch coverage: image detail omitted on wire when empty; file DataURL vs URL vs file_id; etc.
func assertMultimodalChatCompletionRequestJSON(t *testing.T, body []byte) {
	t.Helper()

	//-------------------------------------------------------------------------
	// Group A — Request envelope: valid JSON object with a messages array.
	//-------------------------------------------------------------------------
	var top map[string]any
	require.NoError(t, json.Unmarshal(body, &top))
	require.Contains(t, top, "messages", "chat completions body must include messages")
	msgs, ok := top["messages"].([]any)
	require.True(t, ok, "messages must be a JSON array")
	require.Len(t, msgs, 1, "multimodalUserFixture is a single user turn")
	m0 := msgs[0].(map[string]any)

	//-------------------------------------------------------------------------
	// Group B — Output modalities from [ai.WithOutputModalities] (text + image).
	//
	// Checks that modalities landed at the root of the POST body (provider expects them there for
	// image-capable responses), not nested under each message.
	//-------------------------------------------------------------------------
	require.Contains(t, top, "modalities")
	require.Equal(t, []any{"text", "image"}, top["modalities"],
		"fixture opts request text + image output channels")

	//-------------------------------------------------------------------------
	// Group C — User message content: heterogeneous content[] array.
	//
	// Length must match [multimodalUserFixture].Parts so adding/removing a fixture part without
	// updating assertions fails loudly.
	//-------------------------------------------------------------------------
	require.Contains(t, m0, "content")
	rawParts, ok := m0["content"].([]any)
	require.True(t, ok, "message.content must be a JSON array for multimodal user turns")
	fixture := multimodalUserFixture()
	require.Len(t, rawParts, len(fixture.Parts), "every fixture part must appear once in wire order")

	// p(i) re-decodes body and returns messages[0].content[i] as a map (see [userMessageContentPart]).
	p := func(i int) map[string]any {
		t.Helper()
		return userMessageContentPart(t, body, i)
	}

	// requirePartNestedMap asserts the parent has key K and that K is a JSON object (not a string/array).
	requirePartNestedMap := func(part map[string]any, key string) map[string]any {
		t.Helper()
		require.Contains(t, part, key)
		nested, ok := part[key].(map[string]any)
		require.True(t, ok, "%q should be a JSON object", key)
		return nested
	}

	//-------------------------------------------------------------------------
	// Group D — Text parts (indices 0–1): encodeTextContentPartForJSON
	//
	// Index 0: normal non-empty text (proves "text" key is emitted).
	// Index 1: empty string (still a valid {type,text} object; proves we do not drop empty text parts).
	//-------------------------------------------------------------------------
	pt0 := p(0)
	require.Contains(t, pt0, "type")
	require.Contains(t, pt0, "text")
	require.Equal(t, string(ai.PartKindText), pt0["type"])
	require.Equal(t, "describe", pt0["text"])
	pt1 := p(1)
	require.Contains(t, pt1, "type")
	require.Contains(t, pt1, "text")
	require.Equal(t, string(ai.PartKindText), pt1["type"])
	require.Equal(t, "", pt1["text"])

	//-------------------------------------------------------------------------
	// Group E — image_url parts (indices 2–4): encodeImageURLContentPartForJSON
	//
	// Common: each part is {type, image_url: {url, ...}}.
	// Index 2: Image.Detail set → image_url.detail must appear ("low").
	// Index 3: Image.Detail empty → encoder omits "detail" key entirely (not null).
	// Index 4: URL field holds a data: URL string (same schema as https URL).
	//-------------------------------------------------------------------------
	for _, idx := range []int{2, 3, 4} {
		part := p(idx)
		require.Contains(t, part, "type")
		require.Equal(t, string(ai.PartKindImageURL), part["type"])
		require.Contains(t, part, "image_url")
	}
	iu2 := requirePartNestedMap(p(2), "image_url")
	require.Contains(t, iu2, "url")
	require.Contains(t, iu2, "detail")
	require.Equal(t, "https://example.com/x.png", iu2["url"])
	require.Equal(t, "low", iu2["detail"])
	iu3 := requirePartNestedMap(p(3), "image_url")
	require.Contains(t, iu3, "url")
	_, hasDetail := iu3["detail"]
	require.False(t, hasDetail)
	require.Equal(t, "https://example.com/p.png", iu3["url"])
	iu4 := requirePartNestedMap(p(4), "image_url")
	require.Contains(t, iu4, "url")
	require.Equal(t, "data:image/png;base64,QQ==", iu4["url"])

	//-------------------------------------------------------------------------
	// Group F — file parts (indices 5–9): encodeFileContentPartForJSON
	//
	// Wire object is always {type, file: {...}}. Inner keys vary by FileContent fields:
	//   - file_data: from DataURL or, if DataURL empty, from URL (HTTPS counts).
	//   - If both DataURL and URL set, DataURL wins for file_data (index 7).
	//   - file_id / filename: optional; index 8 has id+name only (no file_data).
	//   - Index 9: file_data + file_id + filename together.
	//-------------------------------------------------------------------------
	for _, idx := range []int{5, 6, 7, 8, 9} {
		part := p(idx)
		require.Contains(t, part, "type")
		require.Equal(t, string(ai.PartKindFile), part["type"])
		require.Contains(t, part, "file")
	}
	// Index 5 — PDF as data URL + filename.
	f5 := requirePartNestedMap(p(5), "file")
	require.Contains(t, f5, "file_data")
	require.Contains(t, f5, "filename")
	require.Equal(t, "data:application/pdf;base64,AAA", f5["file_data"])
	require.Equal(t, "a.pdf", f5["filename"])
	// Index 6 — HTTPS URL copied into file_data + filename.
	f6 := requirePartNestedMap(p(6), "file")
	require.Contains(t, f6, "file_data")
	require.Contains(t, f6, "filename")
	require.Equal(t, "https://example.com/paper.pdf", f6["file_data"])
	require.Equal(t, "paper.pdf", f6["filename"])
	// Index 7 — DataURL and URL both set: file_data must be the data URL (precedence).
	f7 := requirePartNestedMap(p(7), "file")
	require.Contains(t, f7, "file_data")
	require.Equal(t, "data:application/pdf;base64,QQ==", f7["file_data"])
	// Index 8 — Provider file reference only: file_id + filename, no file_data key.
	f8 := requirePartNestedMap(p(8), "file")
	_, hasData := f8["file_data"]
	require.False(t, hasData)
	require.Contains(t, f8, "file_id")
	require.Contains(t, f8, "filename")
	require.Equal(t, "file-abc123", f8["file_id"])
	require.Equal(t, "remote.pdf", f8["filename"])
	// Index 9 — Inline data plus file_id (e.g. upload + attachment id) plus filename.
	f9 := requirePartNestedMap(p(9), "file")
	require.Contains(t, f9, "file_data")
	require.Contains(t, f9, "file_id")
	require.Contains(t, f9, "filename")
	require.Equal(t, "data:application/pdf;base64,QQ==", f9["file_data"])
	require.Equal(t, "file-xyz", f9["file_id"])
	require.Equal(t, "both.pdf", f9["filename"])

	//-------------------------------------------------------------------------
	// Group G — input_audio (indices 10–11): encodeInputAudioContentPartForJSON
	//
	// Shape: {type, input_audio: {data, format}} with base64 payload. Two parts differ only by
	// format string (wav vs mp3) to show the field is passed through verbatim.
	//-------------------------------------------------------------------------
	for _, idx := range []int{10, 11} {
		part := p(idx)
		require.Contains(t, part, "type")
		require.Equal(t, string(ai.PartKindInputAudio), part["type"])
		require.Contains(t, part, "input_audio")
	}
	ia10 := requirePartNestedMap(p(10), "input_audio")
	require.Contains(t, ia10, "format")
	require.Contains(t, ia10, "data")
	require.Equal(t, "wav", ia10["format"])
	require.Equal(t, "Ym9n", ia10["data"])
	ia11 := requirePartNestedMap(p(11), "input_audio")
	require.Contains(t, ia11, "format")
	require.Contains(t, ia11, "data")
	require.Equal(t, "mp3", ia11["format"])
	require.Equal(t, "Ym9n", ia11["data"])

	//-------------------------------------------------------------------------
	// Group H — video_url (index 12): encodeVideoURLContentPartForJSON
	//
	// Shape: {type, video_url: {url}}. Single part; proves video is encoded on the user side too.
	//-------------------------------------------------------------------------
	p12 := p(12)
	require.Contains(t, p12, "type")
	require.Contains(t, p12, "video_url")
	require.Equal(t, string(ai.PartKindVideoURL), p12["type"])
	vu := requirePartNestedMap(p12, "video_url")
	require.Contains(t, vu, "url")
	require.Equal(t, "https://cdn.example.com/clip.mp4", vu["url"])
}

// primaryText collapses assistant/user messages to a single string for assertions: concatenates
// text parts when Parts is set, otherwise returns Content (string-only messages and fallbacks).
func primaryText(msg *ai.ChatMessage) string {
	if msg == nil {
		return ""
	}
	if len(msg.Parts) == 0 {
		return msg.Content
	}
	var b strings.Builder
	for _, p := range msg.Parts {
		if p.Kind == ai.PartKindText && p.Text != "" {
			if b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(p.Text)
		}
	}
	if b.Len() > 0 {
		return b.String()
	}
	return msg.Content
}
