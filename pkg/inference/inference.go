package inference

import (
	"context"
	"net/url"

	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/rotationalio/endeavor/pkg/inference/ai"
	"github.com/rotationalio/endeavor/pkg/inference/mock"
	"github.com/rotationalio/endeavor/pkg/store/errors"
)

func New(conf config.InferenceConfig) (_ InferenceClient, err error) {
	var url *url.URL
	if url, err = url.Parse(conf.EndpointURL); err != nil {
		return nil, err
	}

	// TODO: Add OpenAI client
	switch url.Scheme {
	case Mock:
		return mock.New(), nil
	}

	return nil, errors.ErrUnknownScheme
}

// InferenceClient is an interface for LLM inference using a remote service.
type InferenceClient interface {
	Models(ctx context.Context) ([]*ai.Model, error)
	RemainingBalance(ctx context.Context) (float64, error)

	// Text generation methods
	Generate(ctx context.Context, model string, prompt string, options map[string]any) (*ai.TextResponse, error)
	GenerateStream(ctx context.Context, model string, prompt string, options map[string]any) (chan *ai.TextResponse, error)
	GenerateBatch(ctx context.Context, model string, prompts []string, options map[string]any) ([]*ai.TextResponse, error)

	// Chat completion methods
	ChatComplete(ctx context.Context, model string, messages []map[string]string, options map[string]any) (*ai.ChatResponse, error)
	ChatCompleteStream(ctx context.Context, model string, messages []map[string]string, options map[string]any) (chan *ai.ChatResponse, error)
	ChatCompleteBatch(ctx context.Context, model string, messages [][]map[string]string, options map[string]any) ([]*ai.ChatResponse, error)
}

// Ensure that all clients implement the InferenceClient interface.
var (
	_ InferenceClient = (*mock.Client)(nil)
)
