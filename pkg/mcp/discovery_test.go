package mcp

import (
	"encoding/json"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
)

//=============================================================================
// Integration Conversion
//=============================================================================

// Integration metadata is copied into the SDK-independent catalog record.
func TestCatalogIntegrationPreservesMetadata(t *testing.T) {
	integration, err := catalogIntegration(&sdk.InitializeResult{
		Meta: sdk.Meta{
			"source": "test-server",
			"settings": map[string]any{
				"region": "test",
			},
		},
	})

	require.NoError(t, err)
	require.JSONEq(t, `{"source":"test-server","settings":{"region":"test"}}`, string(integration.Metadata))
}

// Invalid integration metadata is rejected and reported with context.
func TestCatalogIntegrationReturnsMetadataEncodingError(t *testing.T) {
	_, err := catalogIntegration(&sdk.InitializeResult{
		Meta: sdk.Meta{
			"unsupported": make(chan int),
		},
	})

	require.ErrorContains(t, err, "encode MCP metadata")
}

//=============================================================================
// Tool Conversion Errors
//=============================================================================

// Each tool JSON field must be encodable before the tool enters the catalog.
func TestCatalogToolsReturnsEncodingErrors(t *testing.T) {
	tests := []struct {
		name    string
		tool    *sdk.Tool
		message string
	}{
		{
			name: "metadata",
			tool: &sdk.Tool{
				Name: "metadata-error",
				Meta: sdk.Meta{"unsupported": make(chan int)},
			},
			message: `encode MCP tool "metadata-error" metadata`,
		},
		{
			name: "input schema",
			tool: &sdk.Tool{
				Name:        "input-schema-error",
				InputSchema: make(chan int),
			},
			message: `encode MCP tool "input-schema-error" input schema`,
		},
		{
			name: "output schema",
			tool: &sdk.Tool{
				Name:         "output-schema-error",
				OutputSchema: make(chan int),
			},
			message: `encode MCP tool "output-schema-error" output schema`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := catalogTools([]*sdk.Tool{test.tool})

			require.ErrorContains(t, err, test.message)
		})
	}
}

//=============================================================================
// Resource Conversion Errors
//=============================================================================

// Invalid resource metadata stops conversion and identifies the resource URI.
func TestCatalogResourcesReturnsMetadataEncodingError(t *testing.T) {
	_, err := catalogResources([]*sdk.Resource{{
		URI:  "resource://invalid",
		Meta: sdk.Meta{"unsupported": make(chan int)},
	}})

	require.ErrorContains(t, err, `encode MCP resource "resource://invalid" metadata`)
}

//=============================================================================
// Prompt Conversion Errors
//=============================================================================

// Invalid prompt metadata stops conversion and identifies the prompt name.
func TestCatalogPromptsReturnsMetadataEncodingError(t *testing.T) {
	_, err := catalogPrompts([]*sdk.Prompt{{
		Name: "invalid",
		Meta: sdk.Meta{"unsupported": make(chan int)},
	}})

	require.ErrorContains(t, err, `encode MCP prompt "invalid" metadata`)
}

//=============================================================================
// JSON Conversion Errors
//=============================================================================

// Missing values and explicit JSON null are both stored as absent values.
func TestEncodeCatalogJSONReturnsNilForEmptyValues(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		value, err := encodeCatalogJSON(nil)

		require.NoError(t, err)
		require.Nil(t, value)
	})

	t.Run("JSON null", func(t *testing.T) {
		value, err := encodeCatalogJSON(json.RawMessage("null"))

		require.NoError(t, err)
		require.Nil(t, value)
	})
}

// Values that cannot be marshaled return the underlying JSON error.
func TestEncodeCatalogJSONReturnsMarshalError(t *testing.T) {
	_, err := encodeCatalogJSON(make(chan int))

	require.ErrorContains(t, err, "json: unsupported type: chan int")
}
