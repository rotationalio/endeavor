package openai_test

import (
	"context"
	"io"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon/catalog"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/horizon/openai"
)

//=============================================================================
// Decode tests
//=============================================================================

func TestDecodeModelJSON(t *testing.T) {
	model, err := openai.DecodeModelJSON([]byte(exampleModelJSON))
	require.NoError(t, err)
	assertExampleGPT4oModel(t, model)
}

func TestDecodeListJSON(t *testing.T) {
	models, err := openai.DecodeListJSON([]byte(exampleListJSON))
	require.NoError(t, err)
	require.Len(t, models, 3)

	for _, model := range models {
		t.Run(model.Slug, func(t *testing.T) {
			assertExampleGPT4oModel(t, model)
		})
	}
}

// --- Example JSON and Assertion Helpers ---

// Example captured from GET https://api.openai.com/v1/models/gpt-4o
const exampleModelJSON = `{
	"id": "gpt-4o",
	"object": "model",
	"created": 1715367049,
	"owned_by": "system"
}`

const exampleListJSON = `{
	"object": "list",
	"data": [` + exampleModelJSON + `,` + exampleModelJSON + `,` + exampleModelJSON + `]
}`

const (
	expectedGPT4oSlug   = "gpt-4o"
	expectedGPT4oAuthor = "system"
)

var expectedGPT4oPublished = time.Unix(1715367049, 0)

func assertExampleGPT4oModel(t *testing.T, model catalog.Model) {
	t.Helper()

	require.Equal(t, types.ProviderTypeOpenAI, model.ProviderType)
	require.Equal(t, expectedGPT4oSlug, model.Slug)
	require.Equal(t, expectedGPT4oSlug, model.Name)
	require.Empty(t, model.Description)
	require.Equal(t, expectedGPT4oAuthor, model.Author)
	require.Equal(t, expectedGPT4oPublished, model.Published)
	require.Empty(t, model.License)
	require.Zero(t, model.InputModality)
	require.Zero(t, model.OutputModality)
	require.False(t, model.InputModality.IsText())
	require.False(t, model.OutputModality.IsText())
	require.Empty(t, model.Size)
	require.Nil(t, model.ContextSize)
	require.Nil(t, model.InputCost)
	require.Nil(t, model.OutputCost)
	require.Nil(t, model.TPMLimit)
	require.Nil(t, model.RPMLimit)
	require.Nil(t, model.IsModerated)
	require.Empty(t, model.Links)
	require.Empty(t, model.Architecture)
	require.Empty(t, model.Parameters.Parameters)
	require.Empty(t, model.Parameters.Capabilities)
	require.Empty(t, model.Pricing)
	require.Empty(t, model.Limits)
	require.False(t, model.EnergyUsage.Valid)
	require.Zero(t, model.APIType)
	require.Empty(t, model.Endpoint)
	require.Zero(t, model.AuthType)
	require.False(t, model.Restricted)
	require.Empty(t, model.Policies)
}

//=============================================================================
// Live tests
//=============================================================================

func TestDecodeListJSONLive(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping live OpenAI catalog test in short mode")
	}

	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		t.Skip("OPENAI_API_KEY not set")
	}

	body := fetchCatalogJSON(t, "https://api.openai.com/v1/models", "Bearer "+apiKey)

	models, err := openai.DecodeListJSON(body)
	require.NoError(t, err)
	require.Greater(t, len(models), 1)

	for _, model := range models {
		require.Equal(t, types.ProviderTypeOpenAI, model.ProviderType)
		require.NotEmpty(t, model.Slug)
		require.Equal(t, model.Slug, model.Name)
		require.NotEmpty(t, model.Author)
		require.False(t, model.Published.IsZero())
	}
}

func fetchCatalogJSON(t *testing.T, endpoint, authorization string) []byte {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	require.NoError(t, err)
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode, "response: %s", string(body))

	return body
}
