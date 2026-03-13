package horizon_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon"
	"go.rtnl.ai/ulid"
)

func maximalHorizonTask() horizon.Task {
	return horizon.Task{
		ID:           ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV"),
		Name:         "maximal",
		Description:  "Full task description",
		Environment:  horizon.Environment{Name: "staging", Version: 2},
		InputType:    enum.MimeTypeTextPlain,
		InputSchema:  `{"type":"string"}`,
		OutputType:   enum.MimeTypeApplicationJSON,
		OutputSchema: `{"type":"object"}`,
		LLM: horizon.LLM{
			Slug:        "gpt-4",
			ModelParams: map[string]any{"temperature": 0.7, "max_tokens": 100},
		},
		Prompts: horizon.Prompts{
			{Index: 0, Role: enum.RoleTypeSystem, Template: "You are helpful.", Renderer: enum.TemplateFormatSprintf},
			{Index: 1, Role: enum.RoleTypeUser, Template: "Hello {{name}}", Renderer: enum.TemplateFormatJinja},
		},
		Clients: []horizon.ClientConfig{
			{
				ID:       ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FBW"),
				Type:     enum.ClientTypeMCP,
				Name:     "MCP Client",
				Endpoint: "https://mcp.example.com/sse",
				Credentials: &horizon.Credentials{
					Type:   enum.CredentialsTypeAPIKey,
					APIKey: "secret",
				},
			},
			{
				ID:       ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FCX"),
				Type:     enum.ClientTypeInference,
				Name:     "Inference Client",
				Endpoint: "https://api.inference.example.com/v1",
				Credentials: &horizon.Credentials{
					Type:   enum.CredentialsTypeAPIKey,
					APIKey: "inference-key",
				},
			},
		},
		AvailableCapabilities: &horizon.AvailableCapabilities{
			Tools:     []string{"tool1", "tool2"},
			Resources: []string{"res1", "res2"},
			Prompts:   []string{"prompt1", "prompt2"},
		},
	}
}

func TestHorizonTask_Serialize_Maximal(t *testing.T) {
	task := maximalHorizonTask()
	data, err := task.Serialize()
	require.NoError(t, err)
	require.NotEmpty(t, data)

	var m map[string]any
	require.NoError(t, json.Unmarshal(data, &m))

	// All top-level keys are present and core task fields serialize correctly.
	assert.Contains(t, m, "id")
	assert.Contains(t, m, "name")
	assert.Contains(t, m, "description")
	assert.Contains(t, m, "environment")
	assert.Contains(t, m, "input_type")
	assert.Contains(t, m, "input_schema")
	assert.Contains(t, m, "output_type")
	assert.Contains(t, m, "output_schema")
	assert.Contains(t, m, "llm")
	assert.Contains(t, m, "prompts")
	assert.Contains(t, m, "clients")
	assert.Contains(t, m, "available_capabilities")
	assert.Equal(t, "01ARZ3NDEKTSV4RRFFQ69G5FAV", m["id"])
	assert.Equal(t, "maximal", m["name"])
	assert.Equal(t, "Full task description", m["description"])
	assert.Equal(t, `{"type":"string"}`, m["input_schema"])
	assert.Equal(t, `{"type":"object"}`, m["output_schema"])

	// Environment (name, version).
	env, _ := m["environment"].(map[string]any)
	require.NotNil(t, env)
	assert.Equal(t, "staging", env["name"])
	assert.Equal(t, float64(2), env["version"])

	// LLM (slug, model_params).
	llm, _ := m["llm"].(map[string]any)
	require.NotNil(t, llm)
	assert.Equal(t, "gpt-4", llm["slug"])
	modelParams, _ := llm["model_params"].(map[string]any)
	require.NotNil(t, modelParams)
	assert.Equal(t, 0.7, modelParams["temperature"])
	assert.Equal(t, float64(100), modelParams["max_tokens"])

	// Prompts (index, role, template, renderer) for each.
	prompts, _ := m["prompts"].([]any)
	require.Len(t, prompts, 2)
	p0, _ := prompts[0].(map[string]any)
	require.NotNil(t, p0)
	assert.Equal(t, float64(0), p0["index"])
	assert.Equal(t, "system", p0["role"])
	assert.Equal(t, "You are helpful.", p0["template"])
	assert.Equal(t, "sprintf", p0["renderer"])
	p1, _ := prompts[1].(map[string]any)
	require.NotNil(t, p1)
	assert.Equal(t, float64(1), p1["index"])
	assert.Equal(t, "user", p1["role"])
	assert.Equal(t, "Hello {{name}}", p1["template"])
	assert.Equal(t, "jinja", p1["renderer"])

	// Both clients (MCP and inference) with endpoint and credentials.
	clients, _ := m["clients"].([]any)
	require.Len(t, clients, 2)
	mcp, _ := clients[0].(map[string]any)
	require.NotNil(t, mcp)
	assert.Equal(t, "01ARZ3NDEKTSV4RRFFQ69G5FBW", mcp["id"])
	assert.Equal(t, "mcp", mcp["client_type"])
	assert.Equal(t, "MCP Client", mcp["name"])
	assert.Equal(t, "https://mcp.example.com/sse", mcp["endpoint"])
	mcpCreds, _ := mcp["credentials"].(map[string]any)
	require.NotNil(t, mcpCreds)
	assert.Equal(t, "api_key", mcpCreds["type"])
	assert.Equal(t, "secret", mcpCreds["api_key"])
	inf, _ := clients[1].(map[string]any)
	require.NotNil(t, inf)
	assert.Equal(t, "01ARZ3NDEKTSV4RRFFQ69G5FCX", inf["id"])
	assert.Equal(t, "inference", inf["client_type"])
	assert.Equal(t, "Inference Client", inf["name"])
	assert.Equal(t, "https://api.inference.example.com/v1", inf["endpoint"])
	infCreds, _ := inf["credentials"].(map[string]any)
	require.NotNil(t, infCreds)
	assert.Equal(t, "api_key", infCreds["type"])
	assert.Equal(t, "inference-key", infCreds["api_key"])

	// Available capabilities (tools, resources, prompts).
	caps, _ := m["available_capabilities"].(map[string]any)
	require.NotNil(t, caps)
	assert.Equal(t, []any{"tool1", "tool2"}, caps["tools"])
	assert.Equal(t, []any{"res1", "res2"}, caps["resources"])
	assert.Equal(t, []any{"prompt1", "prompt2"}, caps["prompts"])
}

func TestHorizonTask_Deserialize_Maximal(t *testing.T) {
	jsonBytes := []byte(`{
		"id": "01ARZ3NDEKTSV4RRFFQ69G5FAV",
		"name": "maximal",
		"description": "Full task description",
		"environment": {"name": "staging", "version": 2},
		"input_type": "text/plain",
		"input_schema": "{\"type\":\"string\"}",
		"output_type": "application/json",
		"output_schema": "{\"type\":\"object\"}",
		"llm": {"slug": "gpt-4", "model_params": {"temperature": 0.7, "max_tokens": 100}},
		"prompts": [
			{"index": 0, "role": "system", "template": "You are helpful.", "renderer": "sprintf"},
			{"index": 1, "role": "user", "template": "Hello {{name}}", "renderer": "jinja"}
		],
		"clients": [
			{
				"id": "01ARZ3NDEKTSV4RRFFQ69G5FBW",
				"client_type": "mcp",
				"name": "MCP Client",
				"endpoint": "https://mcp.example.com/sse",
				"credentials": {"type": "api_key", "api_key": "secret"}
			},
			{
				"id": "01ARZ3NDEKTSV4RRFFQ69G5FCX",
				"client_type": "inference",
				"name": "Inference Client",
				"endpoint": "https://api.inference.example.com/v1",
				"credentials": {"type": "api_key", "api_key": "inference-key"}
			}
		],
		"available_capabilities": {"tools": ["tool1", "tool2"], "resources": ["res1", "res2"], "prompts": ["prompt1", "prompt2"]}
	}`)
	var task horizon.Task
	err := task.Deserialize(jsonBytes)
	require.NoError(t, err)

	// Core task, environment, I/O types, and LLM.
	assert.Equal(t, ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV"), task.ID)
	assert.Equal(t, "maximal", task.Name)
	assert.Equal(t, "Full task description", task.Description)
	assert.Equal(t, "staging", task.Environment.Name)
	assert.Equal(t, uint(2), task.Environment.Version)
	assert.Equal(t, enum.MimeTypeTextPlain, task.InputType)
	assert.Equal(t, `{"type":"string"}`, task.InputSchema)
	assert.Equal(t, enum.MimeTypeApplicationJSON, task.OutputType)
	assert.Equal(t, `{"type":"object"}`, task.OutputSchema)
	assert.Equal(t, "gpt-4", task.LLM.Slug)
	assert.Equal(t, 0.7, task.LLM.ModelParams["temperature"])
	assert.Equal(t, float64(100), task.LLM.ModelParams["max_tokens"])

	// Prompts (index, role, template, renderer) for both.
	require.Len(t, task.Prompts, 2)
	assert.Equal(t, uint(0), task.Prompts[0].Index)
	assert.Equal(t, enum.RoleTypeSystem, task.Prompts[0].Role)
	assert.Equal(t, "You are helpful.", task.Prompts[0].Template)
	assert.Equal(t, enum.TemplateFormatSprintf, task.Prompts[0].Renderer)
	assert.Equal(t, uint(1), task.Prompts[1].Index)
	assert.Equal(t, enum.RoleTypeUser, task.Prompts[1].Role)
	assert.Equal(t, "Hello {{name}}", task.Prompts[1].Template)
	assert.Equal(t, enum.TemplateFormatJinja, task.Prompts[1].Renderer)

	// Both clients: identity, endpoint, and API key credentials.
	require.Len(t, task.Clients, 2)
	assert.Equal(t, ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FBW"), task.Clients[0].ID)
	assert.Equal(t, enum.ClientTypeMCP, task.Clients[0].Type)
	assert.Equal(t, "MCP Client", task.Clients[0].Name)
	assert.Equal(t, "https://mcp.example.com/sse", task.Clients[0].Endpoint)
	require.NotNil(t, task.Clients[0].Credentials)
	assert.Equal(t, enum.CredentialsTypeAPIKey, task.Clients[0].Credentials.Type)
	assert.Equal(t, "secret", task.Clients[0].Credentials.APIKey)
	assert.Equal(t, ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FCX"), task.Clients[1].ID)
	assert.Equal(t, enum.ClientTypeInference, task.Clients[1].Type)
	assert.Equal(t, "Inference Client", task.Clients[1].Name)
	assert.Equal(t, "https://api.inference.example.com/v1", task.Clients[1].Endpoint)
	require.NotNil(t, task.Clients[1].Credentials)
	assert.Equal(t, enum.CredentialsTypeAPIKey, task.Clients[1].Credentials.Type)
	assert.Equal(t, "inference-key", task.Clients[1].Credentials.APIKey)

	// Available capabilities (tools, resources, prompts).
	require.NotNil(t, task.AvailableCapabilities)
	assert.Equal(t, []string{"tool1", "tool2"}, task.AvailableCapabilities.Tools)
	assert.Equal(t, []string{"res1", "res2"}, task.AvailableCapabilities.Resources)
	assert.Equal(t, []string{"prompt1", "prompt2"}, task.AvailableCapabilities.Prompts)
}

func TestHorizonTask_Roundtrip_Maximal(t *testing.T) {
	task := maximalHorizonTask()
	data, err := task.Serialize()
	require.NoError(t, err)
	var got horizon.Task
	require.NoError(t, got.Deserialize(data))

	// Core task, environment, I/O types, LLM (including model_params).
	assert.Equal(t, task.ID, got.ID)
	assert.Equal(t, task.Name, got.Name)
	assert.Equal(t, task.Description, got.Description)
	assert.Equal(t, task.Environment.Name, got.Environment.Name)
	assert.Equal(t, task.Environment.Version, got.Environment.Version)
	assert.Equal(t, task.InputType, got.InputType)
	assert.Equal(t, task.InputSchema, got.InputSchema)
	assert.Equal(t, task.OutputType, got.OutputType)
	assert.Equal(t, task.OutputSchema, got.OutputSchema)
	assert.Equal(t, task.LLM.Slug, got.LLM.Slug)
	require.Len(t, got.LLM.ModelParams, len(task.LLM.ModelParams))
	assert.Equal(t, task.LLM.ModelParams["temperature"], got.LLM.ModelParams["temperature"])
	assert.Equal(t, float64(100), got.LLM.ModelParams["max_tokens"]) // JSON unmarshals numbers as float64

	// Prompts roundtrip (index, role, template, renderer).
	require.Len(t, got.Prompts, len(task.Prompts))
	for i := range task.Prompts {
		assert.Equal(t, task.Prompts[i].Index, got.Prompts[i].Index)
		assert.Equal(t, task.Prompts[i].Role, got.Prompts[i].Role)
		assert.Equal(t, task.Prompts[i].Template, got.Prompts[i].Template)
		assert.Equal(t, task.Prompts[i].Renderer, got.Prompts[i].Renderer)
	}

	// All clients roundtrip (identity, type, name, endpoint, credentials).
	require.Len(t, got.Clients, len(task.Clients))
	for i := range task.Clients {
		assert.Equal(t, task.Clients[i].ID, got.Clients[i].ID)
		assert.Equal(t, task.Clients[i].Type, got.Clients[i].Type)
		assert.Equal(t, task.Clients[i].Name, got.Clients[i].Name)
		assert.Equal(t, task.Clients[i].Endpoint, got.Clients[i].Endpoint)
		require.NotNil(t, got.Clients[i].Credentials)
		assert.Equal(t, task.Clients[i].Credentials.Type, got.Clients[i].Credentials.Type)
		assert.Equal(t, task.Clients[i].Credentials.APIKey, got.Clients[i].Credentials.APIKey)
	}

	// Available capabilities roundtrip.
	require.NotNil(t, got.AvailableCapabilities)
	assert.Equal(t, task.AvailableCapabilities.Tools, got.AvailableCapabilities.Tools)
	assert.Equal(t, task.AvailableCapabilities.Resources, got.AvailableCapabilities.Resources)
	assert.Equal(t, task.AvailableCapabilities.Prompts, got.AvailableCapabilities.Prompts)
}
