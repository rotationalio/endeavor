//go:build openrouter_integration

package api_test

// Opt-in live tests against OpenRouter. Required env: ENDEAVOR_INFERENCE_API_KEY,
// ENDEAVOR_INFERENCE_ENDPOINT_URL. Optional: ENDEAVOR_INFERENCE_INTEGRATION_MODEL,
// ENDEAVOR_INFERENCE_INTEGRATION_VISION_MODEL, ENDEAVOR_INFERENCE_INTEGRATION_AUDIO_MODEL,
// ENDEAVOR_INFERENCE_INTEGRATION_PDF_MODEL. Optional .env in this directory is loaded via godotenv.
//
//	go test -tags=openrouter_integration -v ./pkg/inference/openrouter/api/v1/...
//
// Shared test helpers live in chat_completion_test.go (same api_test package).

import (
	"context"
	_ "embed"
	"encoding/base64"
	"os"
	"strings"
	"testing"

	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/endeavor/pkg/inference"
	"go.rtnl.ai/endeavor/pkg/inference/ai"
	"go.rtnl.ai/endeavor/pkg/inference/openrouter/api/v1"
)

// integrationTranscriptionWAV is 16 kHz mono PCM WAV (~3s) of clear TTS: "Transcribe this phrase exactly. Purple elephant."
// Generated locally with macOS `say` + ffmpeg; kept in-repo so the test needs no network for the asset.
//
//go:embed testdata/integration_transcription.wav
var integrationTranscriptionWAV []byte

// integrationDocumentPDF is a minimal one-page PDF (Helvetica) whose body text includes codeword 'Xy7QmnK9' for assertions.
//
//go:embed testdata/integration_document.pdf
var integrationDocumentPDF []byte

// TestClient exercises Models, RemainingBalance, ChatComplete, and optional multimodal completion
// against the configured endpoint when integration env vars are set.
func TestClient(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Load optional .env so local runs pick up credentials without exporting vars in the shell.
	_ = godotenv.Load()

	apiKey := strings.TrimSpace(os.Getenv("ENDEAVOR_INFERENCE_API_KEY"))
	if apiKey == "" {
		t.Skip("set ENDEAVOR_INFERENCE_API_KEY to run live OpenRouter tests (see file comment)")
	}
	endpoint := strings.TrimSpace(os.Getenv("ENDEAVOR_INFERENCE_ENDPOINT_URL"))
	if endpoint == "" {
		t.Skip("set ENDEAVOR_INFERENCE_ENDPOINT_URL to run live OpenRouter tests (see file comment)")
	}

	client := getClient(t)
	ctx := context.Background()

	t.Run("ListModels", func(t *testing.T) {
		// Smoke-test mapping from OpenRouter list payload into our normalized ai.Model fields.
		models, err := client.Models(ctx)
		require.NoError(t, err, "Failed to list models")
		require.NotEmpty(t, models, "Expected at least one model, but got none")
		for _, m := range models {
			require.NotEmpty(t, m.ID, "Model ID should not be empty")
			require.NotEmpty(t, m.Name, "Model name should not be empty")
			require.False(t, m.Created.IsZero(), "Model creation date should not be zero")
			require.NotEmpty(t, m.Description, "Model description should not be empty")
			require.NotEmpty(t, m.Slug, "Model slug should not be empty")
			require.Greater(t, m.Context, int64(0), "Model context length should be greater than 0")
		}
	})

	t.Run("RemainingBalance", func(t *testing.T) {
		_, err := client.RemainingBalance(ctx)
		require.NoError(t, err, "Failed to get remaining balance")
	})

	t.Run("ChatCompletion", func(t *testing.T) {
		model := strings.TrimSpace(os.Getenv("ENDEAVOR_INFERENCE_INTEGRATION_MODEL"))
		if model == "" {
			t.Skip("set ENDEAVOR_INFERENCE_INTEGRATION_MODEL to run chat completion live test")
		}

		messages := []*ai.ChatMessage{
			{horizon.RoleUser
				Role:    horizon.RoleUser,
				Content: "Reply with one short sentence.",
			},
		}

		response, err := client.ChatComplete(ctx, model, messages, ai.ReturnUsage())
		require.NoError(t, err, "Failed to get chat completion")
		require.NotEmpty(t, response.Choices, "Expected at least one choice in chat completion response")
		require.NotEmpty(t, primaryText(&response.Choices[0].Message), "Expected non-empty assistant text")
		// Bitwise OR: true if any usage counter is non-zero (some APIs omit one of the three).
		require.NotZero(t, response.Usage.TotalTokens|response.Usage.InputTokens|response.Usage.OutputTokens,
			"Expected usage information in chat completion response")
	})

	t.Run("ChatCompletionMultimodalImageOnly", func(t *testing.T) {
		// Separate env var: text model from INTEGRATION_MODEL may not accept image parts.
		visionModel := strings.TrimSpace(os.Getenv("ENDEAVOR_INFERENCE_INTEGRATION_VISION_MODEL"))
		if visionModel == "" {
			t.Skip("set ENDEAVOR_INFERENCE_INTEGRATION_VISION_MODEL to run multimodal live test")
		}

		messages := []*ai.ChatMessage{
			{horizon.RoleUser
				Role: horizon.RoleUser,
				Parts: []ai.ContentPart{
					{Kind: ai.PartKindText, Text: "What is in this image? Return one word only!"},
					{Kind: ai.PartKindImageURL, Image: &ai.ImageContent{
						// This is a rotational.io favicon image, which is a lighthouse.
						URL:    "https://raw.githubusercontent.com/rotationalio/rotational.io/40b6502bb6162d9020c7543d9575cd8a4371adb4/static/img/favicon.png",
						Detail: "low",
					}},
				},
			},
		}

		response, err := client.ChatComplete(ctx, visionModel, messages, ai.ReturnUsage())
		assistantText := strings.TrimSpace(primaryText(&response.Choices[0].Message))
		require.NoError(t, err, "multimodal chat completion failed")
		require.NotEmpty(t, response.Choices, "expected a choice")
		require.NotEmpty(t, assistantText, "expected assistant text")
		require.Truef(t, strings.Contains(assistantText, "lighthouse"), "assistant text should contain 'lighthouse'; got: %q", assistantText)
		t.Logf("Assistant text (should be 'lighthouse' or something similar): '%s'", assistantText)
	})

	t.Run("ChatCompletionAudioTranscription", func(t *testing.T) {
		// Text/vision integration models often do not accept input_audio; use a model with audio input modality.
		audioModel := strings.TrimSpace(os.Getenv("ENDEAVOR_INFERENCE_INTEGRATION_AUDIO_MODEL"))
		if audioModel == "" {
			t.Skip("set ENDEAVOR_INFERENCE_INTEGRATION_AUDIO_MODEL to run audio transcription live test")
		}

		require.NotEmpty(t, integrationTranscriptionWAV, "embedded transcription fixture missing")
		b64 := base64.StdEncoding.EncodeToString(integrationTranscriptionWAV)
		messages := []*ai.ChatMessage{
			{
				Role: horizon.RoleUser,
				Parts: []ai.ContentPart{
					{Kind: ai.PartKindText, Text: "Transcribe the spoken words verbatim. Reply with only the transcript, no other words."},
					{Kind: ai.PartKindInputAudio, Audio: &ai.AudioContent{
						Data:   b64,
						Format: "wav",
					}},
				},
			},
		}

		response, err := client.ChatComplete(ctx, audioModel, messages, ai.ReturnUsage())
		require.NoError(t, err, "audio transcription chat completion failed")
		require.NotEmpty(t, response.Choices, "expected a choice")
		transcript := strings.ToLower(primaryText(&response.Choices[0].Message))
		require.NotEmpty(t, transcript, "expected non-empty assistant transcript")
		// Fixture ends with an unambiguous phrase so we do not depend on perfect WER on the lead-in sentence.
		require.True(t, strings.Contains(transcript, "purple") && strings.Contains(transcript, "elephant"),
			"transcript should include fixture phrase; got: %q", transcript)
		t.Logf("Transcript (should be 'purple elephant'): %q", transcript)
	})

	t.Run("ChatCompletionPDFDocument", func(t *testing.T) {
		// PDFs are sent as file parts (data URL + filename). OpenRouter parses via file-parser unless the model is native;
		// cloudflare-ai avoids mistral-ocr per-page cost for this smoke test (see OpenRouter PDF docs).
		pdfModel := strings.TrimSpace(os.Getenv("ENDEAVOR_INFERENCE_INTEGRATION_PDF_MODEL"))
		if pdfModel == "" {
			t.Skip("set ENDEAVOR_INFERENCE_INTEGRATION_PDF_MODEL to run PDF document live test")
		}

		require.NotEmpty(t, integrationDocumentPDF, "embedded PDF fixture missing")
		dataURL := "data:application/pdf;base64," + base64.StdEncoding.EncodeToString(integrationDocumentPDF)
		messages := []*ai.ChatMessage{
			{
				Role: horizon.RoleUser,
				Parts: []ai.ContentPart{
					{Kind: ai.PartKindText, Text: "The attached PDF contains a short line of text. Reply with only the exact codeword from that line (alphanumeric, no spaces)."},
					{Kind: ai.PartKindFile, File: &ai.FileContent{
						DataURL:  dataURL,
						Filename: "integration_document.pdf",
					}},
				},
			},
		}

		response, err := client.ChatComplete(ctx, pdfModel, messages,
			ai.ReturnUsage(),
			ai.WithParams(map[string]any{
				"plugins": []any{
					map[string]any{
						"id": "file-parser",
						"pdf": map[string]any{
							"engine": "cloudflare-ai",
						},
					},
				},
			}),
		)
		require.NoError(t, err, "PDF document chat completion failed")
		require.NotEmpty(t, response.Choices, "expected a choice")
		answer := strings.ToLower(strings.TrimSpace(primaryText(&response.Choices[0].Message)))
		require.NotEmpty(t, answer, "expected non-empty assistant reply")
		require.Contains(t, answer, "xy7qmnk9", "assistant should surface PDF codeword; got: %q", answer)
		t.Logf("Assistant reply (should contain 'xy7qmnk9'): %q", answer)
	})

	// TODO: skipped creating video input test and an image gen test for now
}

// getClient returns an OpenRouter client built from config.New().Inference.
func getClient(t *testing.T) inference.Client {
	// need to set static root for config.New() to work
	t.Setenv("ENDEAVOR_STATIC_ROOT", t.TempDir())
	conf, err := config.New()
	if err != nil {
		t.Fatalf("Failed to load configuration: %v", err)
	}

	client, err := api.New(conf.Inference)
	if err != nil {
		t.Fatalf("Failed to create API client: %v", err)
	}
	return client
}
