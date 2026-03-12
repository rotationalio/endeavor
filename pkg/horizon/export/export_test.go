package export

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/enum"
	endeavorerrors "go.rtnl.ai/endeavor/pkg/errors"
	horizonconfig "go.rtnl.ai/endeavor/pkg/horizon/config"
	"go.rtnl.ai/endeavor/pkg/inference"
	infmock "go.rtnl.ai/endeavor/pkg/inference/mock"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/txn"
	"go.rtnl.ai/ulid"
)

//============================================================================
// Tests
//============================================================================

// TestExportHorizonTask_SuccessMaximal asserts that ExportHorizonTask returns a fully populated
// HorizonTask when the experiment has all fields set: task, LLM, two prompts, and
// available capabilities with at least two tools, two resources, and two prompts.
func TestExportHorizonTask_SuccessMaximal(t *testing.T) {
	// --- Setup: IDs for experiment, task, LLM, and capability entities (two of each for lists). ---
	taskID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
	llmID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FBW")
	expID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FCX")
	toolID1 := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FDY")
	toolID2 := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FDZ")
	resourceID1 := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FE0")
	resourceID2 := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FE1")
	capPromptID1 := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FF0")
	capPromptID2 := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FF1")

	// --- Setup: Experiment with two prompts and available capabilities (two tools, two resources, two prompts). ---
	experiment := &models.Experiment{
		BaseModel: models.BaseModel{ID: expID},
		TaskID:    taskID,
		LLMID:     llmID,
		Prompts: models.Prompts{
			{Index: 0, Role: enum.RoleTypeSystem, Template: "You are {{role}}.", Renderer: enum.TemplateFormatJinja},
			{Index: 1, Role: enum.RoleTypeUser, Template: "Hello {{name}}", Renderer: enum.TemplateFormatSprintf},
		},
		AvailableCapabilities: &models.ExperimentCapabilities{
			Tools:     []ulid.ULID{toolID1, toolID2},
			Resources: []ulid.ULID{resourceID1, resourceID2},
			Prompts:   []ulid.ULID{capPromptID1, capPromptID2},
		},
	}
	// --- Setup: Task and LLM (full fields; LLM has two model params for list coverage). ---
	task := &models.Task{
		BaseModel:   models.BaseModel{ID: taskID},
		Name:        "maximal-task",
		Description: "Full task description for export",
		InputType:   enum.MimeTypeTextPlain,
		OutputType:  enum.MimeTypeApplicationJSON,
	}
	llm := &models.LLM{
		BaseModel: models.BaseModel{ID: llmID},
		Slug:      "gpt-4",
	}
	llm.SetParameters(models.ModelParameters{"temperature": 0.7, "max_tokens": 100})

	// --- Setup: Capability entities (MCP tools, resources, prompts) resolved by ID during exportCapabilities. ---
	tool1 := &models.MCPTool{BaseModel: models.BaseModel{ID: toolID1}, Name: "my_tool"}
	tool2 := &models.MCPTool{BaseModel: models.BaseModel{ID: toolID2}, Name: "my_tool_2"}
	resource1 := &models.MCPResource{BaseModel: models.BaseModel{ID: resourceID1}, Name: "my_resource"}
	resource2 := &models.MCPResource{BaseModel: models.BaseModel{ID: resourceID2}, Name: "my_resource_2"}
	mcpPrompt1 := &models.MCPPrompt{BaseModel: models.BaseModel{ID: capPromptID1}, Name: "my_prompt"}
	mcpPrompt2 := &models.MCPPrompt{BaseModel: models.BaseModel{ID: capPromptID2}, Name: "my_prompt_2"}

	// --- Setup: Transaction that stubs all retrieves; callCount tracks Begin calls (main + capabilities). ---
	callCount := 0
	tx := newExportTestTx()
	tx.onRetrieveExperiment = func(any) (*models.Experiment, error) { return experiment, nil }
	tx.onRetrieveTask = func(any) (*models.Task, error) { return task, nil }
	tx.onRetrieveLLM = func(any) (*models.LLM, error) { return llm, nil }
	tx.onRetrieveMCPTool = func(id ulid.ULID) (*models.MCPTool, error) {
		if id == toolID1 {
			return tool1, nil
		}
		return tool2, nil
	}
	tx.onRetrieveMCPResource = func(id ulid.ULID) (*models.MCPResource, error) {
		if id == resourceID1 {
			return resource1, nil
		}
		return resource2, nil
	}
	tx.onRetrieveMCPPrompt = func(id ulid.ULID) (*models.MCPPrompt, error) {
		if id == capPromptID1 {
			return mcpPrompt1, nil
		}
		return mcpPrompt2, nil
	}
	// --- Setup: Store that returns our tx from Begin; wire export package to it. ---
	baseStore, err := mock.Open(nil)
	require.NoError(t, err)
	ms := &exportTestStore{
		Store:   baseStore,
		onBegin: func(context.Context, *sql.TxOptions) (txn.Txn, error) { callCount++; return tx, nil },
	}
	Initialize(ms)
	defer func() { storeInstance = nil }()

	// --- Run export and assert full HorizonTask. ---
	got, err := ExportHorizonTask(expID)
	require.NoError(t, err)
	require.NotNil(t, got)

	// Core task (ID, name, description). Clients are not populated by ExportHorizonTask.
	assert.Equal(t, taskID, got.ID)
	assert.Equal(t, "maximal-task", got.Name)
	assert.Equal(t, "Full task description for export", got.Description)
	assert.Nil(t, got.Clients)

	// Environment (name, version) — currently fixed in export.
	assert.Equal(t, "production", got.Environment.Name)
	assert.Equal(t, uint(1), got.Environment.Version)

	// I/O types and schemas (schemas are empty until implemented in export).
	assert.Equal(t, enum.MimeTypeTextPlain, got.InputType)
	assert.Equal(t, "", got.InputSchema)
	assert.Equal(t, enum.MimeTypeApplicationJSON, got.OutputType)
	assert.Equal(t, "", got.OutputSchema)

	// LLM (slug and model_params; at least two keys).
	assert.Equal(t, "gpt-4", got.LLM.Slug)
	require.Len(t, got.LLM.ModelParams, 2)
	assert.Equal(t, 0.7, got.LLM.ModelParams["temperature"])
	assert.EqualValues(t, 100, got.LLM.ModelParams["max_tokens"])

	// Prompts (index, role, template, renderer) for both.
	require.Len(t, got.Prompts, 2)
	assert.Equal(t, uint(0), got.Prompts[0].Index)
	assert.Equal(t, enum.RoleTypeSystem, got.Prompts[0].Role)
	assert.Equal(t, "You are {{role}}.", got.Prompts[0].Template)
	assert.Equal(t, enum.TemplateFormatJinja, got.Prompts[0].Renderer)
	assert.Equal(t, uint(1), got.Prompts[1].Index)
	assert.Equal(t, enum.RoleTypeUser, got.Prompts[1].Role)
	assert.Equal(t, "Hello {{name}}", got.Prompts[1].Template)
	assert.Equal(t, enum.TemplateFormatSprintf, got.Prompts[1].Renderer)

	// Available capabilities (tools, resources, prompts — at least two each).
	require.NotNil(t, got.AvailableCapabilities)
	assert.Equal(t, []string{"my_tool", "my_tool_2"}, got.AvailableCapabilities.Tools)
	assert.Equal(t, []string{"my_resource", "my_resource_2"}, got.AvailableCapabilities.Resources)
	assert.Equal(t, []string{"my_prompt", "my_prompt_2"}, got.AvailableCapabilities.Prompts)

	// Export uses multiple transactions (main tx rolled back, capabilities tx committed).
	assert.GreaterOrEqual(t, callCount, 2)
}

// TestExportHorizonTask_ErrorBeginFails ensures ExportHorizonTask returns the error when store.Begin fails.
// Setup: Store whose Begin returns a fixed error. When export calls Begin, it gets that error immediately
// and never reaches experiment/task/LLM retrieval. We assert the returned error is the same instance.
func TestExportHorizonTask_ErrorBeginFails(t *testing.T) {
	expID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FCX")
	beginErr := errors.New("begin failed")
	baseStore, err := mock.Open(nil)
	require.NoError(t, err)
	ms := &exportTestStore{
		Store:   baseStore,
		onBegin: func(context.Context, *sql.TxOptions) (txn.Txn, error) { return nil, beginErr },
	}
	Initialize(ms)
	defer func() { storeInstance = nil }()

	got, err := ExportHorizonTask(expID)
	assert.Nil(t, got)
	assert.Same(t, beginErr, err)
}

// TestExportHorizonTask_ErrorExperimentNotFound ensures ExportHorizonTask returns ErrNotFound when the experiment is missing.
// Setup: Begin succeeds and returns a tx; RetrieveExperiment(expID) returns nil, ErrNotFound. Export
// fails at the first retrieval and returns that error; no task/LLM/capabilities are requested.
func TestExportHorizonTask_ErrorExperimentNotFound(t *testing.T) {
	expID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FCX")
	expErr := endeavorerrors.ErrNotFound
	tx := newExportTestTx()
	tx.onRetrieveExperiment = func(any) (*models.Experiment, error) { return nil, expErr }
	baseStore, err := mock.Open(nil)
	require.NoError(t, err)
	ms := &exportTestStore{Store: baseStore, onBegin: func(context.Context, *sql.TxOptions) (txn.Txn, error) { return tx, nil }}
	Initialize(ms)
	defer func() { storeInstance = nil }()

	got, err := ExportHorizonTask(expID)
	assert.Nil(t, got)
	assert.ErrorIs(t, err, expErr)
}

// TestExportHorizonTask_ErrorTaskNotFound ensures ExportHorizonTask returns ErrNotFound when the task is missing.
// Setup: Experiment is returned (with TaskID/LLMID); RetrieveTask returns nil, ErrNotFound. Export loads
// the experiment, then fails when resolving the task and returns that error; LLM is never requested.
func TestExportHorizonTask_ErrorTaskNotFound(t *testing.T) {
	expID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FCX")
	taskID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
	llmID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FBW")
	taskErr := endeavorerrors.ErrNotFound
	tx := newExportTestTx()
	tx.onRetrieveExperiment = func(any) (*models.Experiment, error) {
		return &models.Experiment{TaskID: taskID, LLMID: llmID, Prompts: models.Prompts{}}, nil
	}
	tx.onRetrieveTask = func(any) (*models.Task, error) { return nil, taskErr }
	baseStore, err := mock.Open(nil)
	require.NoError(t, err)
	ms := &exportTestStore{Store: baseStore, onBegin: func(context.Context, *sql.TxOptions) (txn.Txn, error) { return tx, nil }}
	Initialize(ms)
	defer func() { storeInstance = nil }()

	got, err := ExportHorizonTask(expID)
	assert.Nil(t, got)
	assert.ErrorIs(t, err, taskErr)
}

// TestExportHorizonTask_ErrorLLMNotFound ensures ExportHorizonTask returns ErrNotFound when the LLM is missing.
// Setup: Experiment and task are returned; RetrieveLLM returns nil, ErrNotFound. Export loads experiment
// and task, then fails when resolving the LLM and returns that error.
func TestExportHorizonTask_ErrorLLMNotFound(t *testing.T) {
	expID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FCX")
	taskID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
	llmID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FBW")
	llmErr := endeavorerrors.ErrNotFound
	tx := newExportTestTx()
	tx.onRetrieveExperiment = func(any) (*models.Experiment, error) {
		return &models.Experiment{TaskID: taskID, LLMID: llmID, Prompts: models.Prompts{}}, nil
	}
	tx.onRetrieveTask = func(any) (*models.Task, error) { return &models.Task{BaseModel: models.BaseModel{ID: taskID}}, nil }
	tx.onRetrieveLLM = func(any) (*models.LLM, error) { return nil, llmErr }
	baseStore, err := mock.Open(nil)
	require.NoError(t, err)
	ms := &exportTestStore{Store: baseStore, onBegin: func(context.Context, *sql.TxOptions) (txn.Txn, error) { return tx, nil }}
	Initialize(ms)
	defer func() { storeInstance = nil }()

	got, err := ExportHorizonTask(expID)
	assert.Nil(t, got)
	assert.ErrorIs(t, err, llmErr)
}

// TestExportHorizonTask_ErrorCapabilitiesPath ensures ExportHorizonTask returns the error when
// resolving a capability (e.g. MCP tool) fails during exportCapabilities.
// Setup: Experiment has AvailableCapabilities with one tool ID. Main path (experiment, task, LLM) succeeds.
// A second Begin is used for exportCapabilities; RetrieveMCPTool(toolID) returns nil, ErrNotFound. Export
// fails inside exportCapabilities and returns that error.
func TestExportHorizonTask_ErrorCapabilitiesPath(t *testing.T) {
	expID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FCX")
	taskID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
	llmID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FBW")
	toolID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FDY")
	capErr := endeavorerrors.ErrNotFound
	experiment := &models.Experiment{
		BaseModel:             models.BaseModel{ID: expID},
		TaskID:                taskID,
		LLMID:                 llmID,
		Prompts:               models.Prompts{},
		AvailableCapabilities: &models.ExperimentCapabilities{Tools: []ulid.ULID{toolID}},
	}
	task := &models.Task{BaseModel: models.BaseModel{ID: taskID}, Name: "x", InputType: enum.MimeTypeTextPlain, OutputType: enum.MimeTypeTextPlain}
	llm := &models.LLM{BaseModel: models.BaseModel{ID: llmID}, Slug: "m"}
	tx := newExportTestTx()
	tx.onRetrieveExperiment = func(any) (*models.Experiment, error) { return experiment, nil }
	tx.onRetrieveTask = func(any) (*models.Task, error) { return task, nil }
	tx.onRetrieveLLM = func(any) (*models.LLM, error) { return llm, nil }
	tx.onRetrieveMCPTool = func(ulid.ULID) (*models.MCPTool, error) { return nil, capErr }
	baseStore, err := mock.Open(nil)
	require.NoError(t, err)
	ms := &exportTestStore{Store: baseStore, onBegin: func(context.Context, *sql.TxOptions) (txn.Txn, error) { return tx, nil }}
	Initialize(ms)
	defer func() { storeInstance = nil }()

	got, err := ExportHorizonTask(expID)
	assert.Nil(t, got)
	assert.ErrorIs(t, err, capErr)
}

// TestExportClient_InferenceClient asserts ExportClient returns a full ClientConfig for an inference client
// (type, name, endpoint, credentials type and API key).
// Setup: Use the mock inference client (no server). ExportClient(type switch) calls client.Export() and
// we assert all fields of the returned ClientConfig.
func TestExportClient_InferenceClient(t *testing.T) {
	infClient := infmock.New()

	got, err := ExportClient(infClient)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.IsType(t, (*horizonconfig.ClientConfig)(nil), got)

	// Identity and endpoint.
	assert.False(t, got.ID.IsZero(), "inference export uses generated ID")
	assert.Equal(t, enum.ClientTypeInference, got.Type)
	assert.Equal(t, "Mock Client", got.Name)
	assert.Equal(t, "mock://localhost:8080", got.Endpoint)

	// Credentials (API key).
	require.NotNil(t, got.Credentials)
	assert.Equal(t, enum.CredentialsTypeAPIKey, got.Credentials.Type)
	assert.Equal(t, "mock", got.Credentials.APIKey)
}

// setExportTestConfig sets the global config to a valid testing config so that
// mcp.RegisterSessionForTest (which calls config.Get().IsTesting()) does not trigger env-based config load.
func setExportTestConfig(t *testing.T) {
	t.Helper()
	conf, err := (config.Config{
		Mode:         gin.TestMode,
		BindAddr:     ":0",
		Origin:       "http://localhost:8000",
		AllowOrigins: []string{"http://localhost:8000"},
		DatabaseURL:  "mock:///",
		Static: config.StaticConfig{
			Serve: false,
			URL:   "https://example.com/static",
		},
		Auth: config.AuthConfig{
			QuarterdeckURL: "http://localhost:8888",
			Audience:       "http://localhost:8000",
		},
		CSRF:      config.CSRFConfig{CookieTTL: 15 * time.Minute},
		Inference: config.InferenceConfig{EndpointURL: "mock://", APIKey: "apikey"},
		Radish:    config.RadishConfig{Workers: 1, QueueSize: 0},
		MCP:       config.MCPConfig{RefreshControllerInterval: time.Minute, IntegrationRefreshInterval: time.Hour},
		Blobs:     blobs.Config{URI: "file:///blobs"},
	}).Mark()
	require.NoError(t, err)
	config.Set(conf)
}

// TestExportClient_MCPClient asserts ExportClient returns a full ClientConfig for an MCP session
// (ID, type, name, endpoint). MCP export does not populate credentials.
// Setup: Real MCP server (httptest), client connects to get a session. Session is registered with
// RegisterSessionForTest(integrationID, session) so ReverseLookup(session.ID()) returns integrationID.
// Store stubs RetrieveIntegration to return the integration (name, endpoint). ExportClient(session)
// looks up integration by session ID and builds ClientConfig from it.
func TestExportClient_MCPClient(t *testing.T) {
	setExportTestConfig(t)
	mcp.Initialize(nil, nil, config.MCPConfig{})

	srv := mcpsdk.NewServer(&mcpsdk.Implementation{Name: "test"}, nil)
	h := mcpsdk.NewStreamableHTTPHandler(func(*http.Request) *mcpsdk.Server { return srv }, nil)
	ts := httptest.NewServer(h)
	defer ts.Close()

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client"}, nil)
	session, err := client.Connect(context.Background(), &mcpsdk.StreamableClientTransport{Endpoint: ts.URL}, nil)
	require.NoError(t, err)
	defer session.Close()

	integrationID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")
	mcp.RegisterSessionForTest(integrationID, session)

	integration := &models.Integration{
		BaseModel: models.BaseModel{ID: integrationID},
		Name:      "Test MCP Integration",
		Endpoint:  ts.URL,
	}

	baseStore, err := mock.Open(nil)
	require.NoError(t, err)
	ms := &exportTestStore{
		Store: baseStore,
		onRetrieveIntegration: func(context.Context, ulid.ULID) (*models.Integration, error) {
			return integration, nil
		},
	}
	Initialize(ms)
	defer func() { storeInstance = nil }()

	got, err := ExportClient(session)
	require.NoError(t, err)
	require.NotNil(t, got)

	// Identity, type, name, endpoint (credentials not set by MCP export).
	assert.Equal(t, integrationID, got.ID)
	assert.Equal(t, enum.ClientTypeMCP, got.Type)
	assert.Equal(t, "Test MCP Integration", got.Name)
	assert.Equal(t, ts.URL, got.Endpoint)
	assert.Nil(t, got.Credentials)
}

// TestExportClient_MCPClient_SessionNotFound ensures ExportClient returns ErrSessionNotFound
// when the MCP session is not registered (ReverseLookup returns nil).
// Setup: Real MCP server and a connected session, but we do NOT call RegisterSessionForTest. So when
// ExportClient(session) runs, ReverseLookup(session.ID()) returns nil; exportMCPClientConfig returns
// ErrSessionNotFound before it ever calls the store.
func TestExportClient_MCPClient_SessionNotFound(t *testing.T) {
	setExportTestConfig(t)
	mcp.Initialize(nil, nil, config.MCPConfig{})

	srv := mcpsdk.NewServer(&mcpsdk.Implementation{Name: "test"}, nil)
	h := mcpsdk.NewStreamableHTTPHandler(func(*http.Request) *mcpsdk.Server { return srv }, nil)
	ts := httptest.NewServer(h)
	defer ts.Close()

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client"}, nil)
	session, err := client.Connect(context.Background(), &mcpsdk.StreamableClientTransport{Endpoint: ts.URL}, nil)
	require.NoError(t, err)
	defer session.Close()
	// Do NOT register this session — ReverseLookup(session.ID()) will return nil.

	ms, err := mock.Open(nil)
	require.NoError(t, err)
	Initialize(ms)
	defer func() { storeInstance = nil }()

	got, err := ExportClient(session)
	assert.Nil(t, got)
	assert.ErrorIs(t, err, endeavorerrors.ErrSessionNotFound)
}

// TestExportClient_UnknownType ensures ExportClient returns an error for unsupported client types.
// Setup: Pass a value that is not *ClientSession, ClientSession, or inference.Client (e.g. int). The
// type switch fails, ExportClient returns an error whose message includes "unknown type" and the type name.
func TestExportClient_UnknownType(t *testing.T) {
	got, err := ExportClient(42)
	assert.Nil(t, got)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown type")
	assert.Contains(t, err.Error(), "int")
}

//============================================================================
// Test Helpers
//============================================================================

// exportTestStore wraps *mock.Store and overrides Close, Begin, and RetrieveIntegration
// so export tests can stub behavior without changing the mock package.
type exportTestStore struct {
	*mock.Store
	onClose               func() error
	onBegin               func(context.Context, *sql.TxOptions) (txn.Txn, error)
	onRetrieveIntegration func(context.Context, ulid.ULID) (*models.Integration, error)
}

func (s *exportTestStore) Close() error {
	if s.onClose != nil {
		return s.onClose()
	}
	return s.Store.Close()
}

func (s *exportTestStore) Begin(ctx context.Context, opts *sql.TxOptions) (txn.Txn, error) {
	if s.onBegin != nil {
		return s.onBegin(ctx, opts)
	}
	return s.Store.Begin(ctx, opts)
}

func (s *exportTestStore) RetrieveIntegration(ctx context.Context, id ulid.ULID) (*models.Integration, error) {
	if s.onRetrieveIntegration != nil {
		return s.onRetrieveIntegration(ctx, id)
	}
	return s.Store.RetrieveIntegration(ctx, id)
}

// exportTestTx implements txn.Txn by embedding *mock.Tx and overriding
// the retrieve methods used by ExportHorizonTask and exportCapabilities.
type exportTestTx struct {
	*mock.Tx
	onRetrieveExperiment  func(any) (*models.Experiment, error)
	onRetrieveTask        func(any) (*models.Task, error)
	onRetrieveLLM         func(any) (*models.LLM, error)
	onRetrieveMCPTool     func(ulid.ULID) (*models.MCPTool, error)
	onRetrieveMCPResource func(ulid.ULID) (*models.MCPResource, error)
	onRetrieveMCPPrompt   func(ulid.ULID) (*models.MCPPrompt, error)
}

func (t *exportTestTx) RetrieveExperiment(id any) (*models.Experiment, error) {
	if t.onRetrieveExperiment != nil {
		return t.onRetrieveExperiment(id)
	}
	return t.Tx.RetrieveExperiment(id)
}

func (t *exportTestTx) RetrieveTask(id any) (*models.Task, error) {
	if t.onRetrieveTask != nil {
		return t.onRetrieveTask(id)
	}
	return t.Tx.RetrieveTask(id)
}

func (t *exportTestTx) RetrieveLLM(id any) (*models.LLM, error) {
	if t.onRetrieveLLM != nil {
		return t.onRetrieveLLM(id)
	}
	return t.Tx.RetrieveLLM(id)
}

func (t *exportTestTx) RetrieveMCPTool(id ulid.ULID) (*models.MCPTool, error) {
	if t.onRetrieveMCPTool != nil {
		return t.onRetrieveMCPTool(id)
	}
	return t.Tx.RetrieveMCPTool(id)
}

func (t *exportTestTx) RetrieveMCPResource(id ulid.ULID) (*models.MCPResource, error) {
	if t.onRetrieveMCPResource != nil {
		return t.onRetrieveMCPResource(id)
	}
	return t.Tx.RetrieveMCPResource(id)
}

func (t *exportTestTx) RetrieveMCPPrompt(id ulid.ULID) (*models.MCPPrompt, error) {
	if t.onRetrieveMCPPrompt != nil {
		return t.onRetrieveMCPPrompt(id)
	}
	return t.Tx.RetrieveMCPPrompt(id)
}

// Ensure ExportClient accepts inference.Client interface (not only *mock.Client).
var _ inference.Client = (*infmock.Client)(nil)

// newExportTestTx returns an exportTestTx with a properly initialized *mock.Tx.
func newExportTestTx() *exportTestTx {
	ms, err := mock.Open(nil)
	if err != nil {
		panic(err)
	}
	baseTx, err := ms.Begin(context.Background(), store.ReadOpts)
	if err != nil {
		panic(err)
	}
	return &exportTestTx{Tx: baseTx.(*mock.Tx)}
}
