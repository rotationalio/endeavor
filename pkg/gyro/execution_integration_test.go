package gyro_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/gyro/execution"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mcp/adapter"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	storesuite "go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/horizon/capabilities"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/horizon/prompts"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/horizon/schema"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

// Experiment tool calls save both inference rounds on one generation.
func (s *experimentGenerationSuite) TestExperimentSelectedToolExecution() {
	f := s.prepareToolExecution()
	generation, err := s.Gyro.ExecuteExperiment(s.Context(), f.association)
	s.Require().NoError(err)
	s.Require().Equal("final answer", generation.OutputText.String)
	s.Require().Equal(int64(2), generation.Invocations.Int64)
	s.Require().Equal(int64(1), generation.ToolCalls.Int64)
	s.Require().Equal(int64(6), generation.TotalTokens.Int64)
	f.assertToolUsage(0)
}

// Release prompts, parameters, and tools stay frozen after experiment edits.
func (s *experimentGenerationSuite) TestFrozenReleaseSelectedToolExecution() {
	f := s.prepareToolExecution()
	release := f.publishRelease()

	// Change the source experiment after creating the release.
	experiment := f.association.Experiment
	experiment.Prompts = fields.NullJSONB{JSONB: fields.JSONB(`[{"index":0,"role":"user","content":"changed experiment","renderer":"go"}]`), Valid: true}
	experiment.Parameters = fields.NullJSONB{JSONB: fields.JSONB(`{"temperature":0.9}`), Valid: true}
	s.Require().NoError(s.Store.UpdateExperiment(s.Context(), experiment))
	s.Require().NoError(s.Store.WithTx(s.Context(), nil, func(tx *store.Txn) error {
		_, err := tx.ReconcileExperimentCapabilities(experiment.ID, nil)
		return err
	}))

	// The request checks in the mock must still see the original snapshot.
	rec := f.requestRelease()
	s.Require().Equal(http.StatusOK, rec.Code, rec.Body.String())
	s.Require().Equal(2, f.rounds)
	generations, err := s.Store.ListGenerationsForRelease(s.Context(), release.ID, &filter.Filter{})
	s.Require().NoError(err)
	s.Require().Len(generations, 1)
	s.Require().False(generations[0].ExperimentID.Valid)
	s.Require().Equal("final answer", generations[0].OutputText.String)
	s.Require().Equal(int64(6), generations[0].TotalTokens.Int64)
	f.assertToolUsage(0)
}

// A corrective tool error is returned to the model without exposing its cause.
func (s *experimentGenerationSuite) TestReleaseCorrectiveToolError() {
	f := s.prepareToolExecution()
	f.client.err = &mcp.ToolError{Correctable: true, Message: "try another query", Cause: errors.New("private diagnostic")}
	release := f.publishRelease()
	rec := f.requestRelease()
	s.Require().Equal(http.StatusOK, rec.Code, rec.Body.String())
	s.Require().Equal(2, f.rounds)

	// The failed tool call still counts, but the completed generation succeeds.
	generations, err := s.Store.ListGenerationsForRelease(s.Context(), release.ID, &filter.Filter{})
	s.Require().NoError(err)
	s.Require().Len(generations, 1)
	s.Require().False(generations[0].Error.Valid)
	s.Require().Equal("final answer", generations[0].OutputText.String)
	f.assertToolUsage(1)
}

// A terminal tool error stops inference and saves one failed generation.
func (s *experimentGenerationSuite) TestReleaseTerminalToolError() {
	f := s.prepareToolExecution()
	f.client.err = &mcp.ToolError{Cause: errors.New("private diagnostic")}
	release := f.publishRelease()
	rec := f.requestRelease()
	s.Require().Equal(http.StatusInternalServerError, rec.Code)
	s.Require().Equal(1, f.rounds)
	s.Require().NotContains(rec.Body.String(), "private diagnostic")
	generations, err := s.Store.ListGenerationsForRelease(s.Context(), release.ID, &filter.Filter{})
	s.Require().NoError(err)
	s.Require().Len(generations, 1)
	s.Require().True(generations[0].Error.Valid)
	s.Require().Equal(int64(3), generations[0].TotalTokens.Int64)
	f.assertToolUsage(1)
}

// Interrupted inference still saves consumed tokens, errors, and any accepted output.
func (s *experimentGenerationSuite) TestInterruptedInferenceSavesUsage() {
	for _, test := range []struct {
		name   string
		cancel bool
		output string
	}{
		{name: "partial response", output: "partial answer"},
		{name: "cancelled request", cancel: true},
	} {
		s.Run(test.name, func() {
			experiment, versions := s.createExperimentWithTestCases(s.Context(), 1)
			association, err := s.Store.RetrieveExperimentTestCase(s.Context(), experiment.ID, versions[0])
			s.Require().NoError(err)
			ctx, cancel := context.WithCancel(s.Context())
			defer cancel()
			inferenceErr := errors.New("inference interrupted")
			calls := 0
			s.Mock.OnGenerate = func(_ context.Context, req *provider.Request) (*provider.Response, error) {
				calls++
				if test.cancel {
					cancel()
					inferenceErr = ctx.Err()
				}
				return &provider.Response{
					Model:  req.Model,
					Usage:  provider.Usage{InputTokens: 2, OutputTokens: 1, TotalTokens: 3},
					Output: prompts.Prompts{{Role: prompts.RoleAssistant, Type: prompts.TypeMessage, Content: "partial answer"}},
				}, inferenceErr
			}

			// Finalization must still work after the caller cancels.
			generation, err := s.Gyro.ExecuteExperiment(ctx, association)
			s.Require().ErrorIs(err, inferenceErr)
			s.Require().NotNil(generation)
			saved, err := s.Store.RetrieveGeneration(s.Context(), generation.ID)
			s.Require().NoError(err)
			s.Require().Equal(test.output, saved.OutputText.String)
			s.Require().Contains(saved.Error.String, inferenceErr.Error())
			s.Require().Equal(int64(3), saved.TotalTokens.Int64)
			s.Require().Equal(1, calls)

			// Horizon drops cancelled content, but accounts its consumed tokens.
			experiment, err = s.Store.RetrieveExperiment(s.Context(), experiment.ID)
			s.Require().NoError(err)
			usage, err := s.Store.RetrieveUsage(s.Context(), experiment.UsageID.ULID)
			s.Require().NoError(err)
			s.Require().Equal(uint64(1), usage.Invocations)
			s.Require().Equal(uint64(1), usage.Errors)
			s.Require().Equal(int64(3), usage.TotalTokens.Total())
		})
	}
}

// Compass runs keep their inputs separate and record usage without generations.
func (s *experimentGenerationSuite) TestCompassUsageOnlyRuns() {
	before, err := s.Store.ListGenerations(s.Context(), &filter.Filter{})
	s.Require().NoError(err)
	gyro.SetForTest(s.T(), s.Gyro)

	// Leave the provider unset to exercise default-provider resolution.
	tsk := &task.Task{Slug: "compass", Output: &schema.Output{Modality: modality.Text}}
	experiment, versions := s.createExperimentWithTestCases(s.Context(), 1)
	association, err := s.Store.RetrieveExperimentTestCase(s.Context(), experiment.ID, versions[0])
	s.Require().NoError(err)
	definition, err := association.Experiment.Horizon()
	s.Require().NoError(err)
	tsk.Prompts = definition.Prompts
	tsk.Model = definition.Model

	// Compass tasks use the usage-only policy, not release attribution.
	s.Require().NoError(execution.Stamp(tsk, execution.UsageOnly))
	s.Require().NoError(gyro.ReplaceCompassTasks(map[string]*task.Task{"compass": tsk}))

	// Echo the input so crossed request state shows up in the response.
	s.Mock.OnGenerate = func(_ context.Context, req *provider.Request) (*provider.Response, error) {
		return &provider.Response{Model: req.Model, Usage: provider.Usage{InputTokens: 1, OutputTokens: 1, TotalTokens: 2}, Output: prompts.Prompts{{Role: prompts.RoleAssistant, Type: prompts.TypeMessage, Content: req.Input[0].Content}}}, nil
	}

	// Send concurrent requests through the same handler.
	const runs = 4
	responses := make([]*httptest.ResponseRecorder, runs)
	var wg sync.WaitGroup
	for i := range runs {
		wg.Go(func() {
			responses[i] = httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/compass?context="+string(rune('a'+i)), nil)
			gyro.HandleHTTP(responses[i], req)
		})
	}
	wg.Wait()
	for i, rec := range responses {
		s.Require().Equal(http.StatusOK, rec.Code, rec.Body.String())
		var output task.Output
		s.Require().NoError(json.Unmarshal(rec.Body.Bytes(), &output))
		s.Require().Equal(string(rune('a'+i)), output.Output)
	}

	// All runs count toward usage; none should add a generation.
	rows, err := s.Store.ListGenerations(s.Context(), &filter.Filter{})
	s.Require().NoError(err)
	s.Require().ElementsMatch(before, rows)
	p, err := s.Store.RetrieveProvider(s.Context(), s.Provider.ID)
	s.Require().NoError(err)
	usage, err := s.Store.RetrieveUsage(s.Context(), p.UsageID.ULID)
	s.Require().NoError(err)
	s.Require().Equal(uint64(runs), usage.Invocations)
	s.Require().Equal(int64(runs*2), usage.TotalTokens.Total())
}

// toolExecutionFixture holds the common setup for independent tool-loop tests.
type toolExecutionFixture struct {
	s           *experimentGenerationSuite
	association *models.ExperimentTestCase
	definition  *task.Task
	client      *loopToolClient
	rounds      int
	prompt      string
}

// prepareToolExecution selects one stored tool and mocks only remote calls.
func (s *experimentGenerationSuite) prepareToolExecution() *toolExecutionFixture {
	s.T().Helper()
	ctx := s.Context()
	experiment, versions := s.createExperimentWithTestCases(ctx, 1)
	integration := storesuite.NewIntegration()
	integration.Name = "Search"
	s.Require().NoError(s.Store.CreateIntegration(ctx, integration))
	inputSchema := storesuite.NewSchema()
	inputSchema.Data = sql.NullString{String: `{"type":"object","properties":{"query":{"type":"string"}},"required":["query"]}`, Valid: true}
	s.Require().NoError(s.Store.CreateSchema(ctx, inputSchema))
	tool := storesuite.NewMCPTool()
	tool.IntegrationID = integration.ID
	tool.Name = "lookup"
	tool.InputSchemaID = ulid.NullULID{ULID: inputSchema.ID, Valid: true}
	s.Require().NoError(s.Store.CreateMCPTool(ctx, tool))
	s.Require().NoError(s.Store.WithTx(ctx, nil, func(tx *store.Txn) error {
		_, err := tx.ReconcileExperimentCapabilities(experiment.ID, models.ExperimentCapabilities{{Type: resource.IntegrationTool, ID: tool.ID}})
		return err
	}))

	// Use the production storage adapter for selections, schemas, and accounting.
	storage := adapter.New(s.Store)
	f := &toolExecutionFixture{s: s, client: &loopToolClient{t: s.T(), serverID: integration.ID}}
	loader, err := mcp.NewToolService(storage, f.client)
	s.Require().NoError(err)
	s.Gyro.SetMCPDependenciesForTest(gyro.MCPDependencies{Selections: storage, Tools: loader, Usage: storage})
	gyro.SetForTest(s.T(), s.Gyro)
	f.association, err = s.Store.RetrieveExperimentTestCase(ctx, experiment.ID, versions[0])
	s.Require().NoError(err)
	f.definition, err = f.association.Experiment.Horizon()
	s.Require().NoError(err)
	input, err := f.association.TestCaseVersion.Horizon()
	s.Require().NoError(err)
	messages, err := f.definition.Prompts.Render(input.Context)
	s.Require().NoError(err)
	f.prompt = messages[0].Content

	// The first response requests a tool; the second consumes its correlated result.
	s.Mock.OnGenerate = func(_ context.Context, req *provider.Request) (*provider.Response, error) {
		f.rounds++
		s.Require().Equal(f.definition.Model.Slug, req.Model)
		s.Require().Equal(f.prompt, req.Input[0].Content)
		s.Require().Len(req.Tools, 1)
		s.Require().Equal(capabilities.Name("search__lookup"), req.Tools[0].Name)
		s.Require().JSONEq(inputSchema.Data.String, string(req.Tools[0].InputSchema.Data))
		parameters, err := json.Marshal(req.Params)
		s.Require().NoError(err)
		s.Require().JSONEq(`{"temperature":0.1}`, string(parameters))
		response := &provider.Response{Model: req.Model, Usage: provider.Usage{InputTokens: 2, OutputTokens: 1, TotalTokens: 3}}
		if f.rounds == 1 {
			response.Output = prompts.Prompts{{Role: prompts.RoleAssistant, Type: prompts.TypeToolCall, ToolCalls: []prompts.ToolCall{{CallID: "lookup-call", Name: "search__lookup", Arguments: `{"query":"frozen"}`}}}}
		} else {
			// Private diagnostics must never become tool-result content.
			s.Require().Equal(2, f.rounds, "unexpected additional inference")
			last := req.Input[len(req.Input)-1]
			s.Require().Len(last.ToolResults, 1)
			s.Require().Equal("lookup-call", last.ToolResults[0].CallID)
			s.Require().NotContains(last.ToolResults[0].Content, "private diagnostic")
			if f.client.err == nil {
				s.Require().Contains(last.ToolResults[0].Content, "found")
			} else {
				s.Require().Contains(last.ToolResults[0].Content, "try another query")
			}
			response.Output = prompts.Prompts{{Role: prompts.RoleAssistant, Type: prompts.TypeMessage, Content: "final answer"}}
		}
		return response, nil
	}
	return f
}

// publishRelease snapshots the experiment and exercises a stored provider override.
func (f *toolExecutionFixture) publishRelease() *models.Release {
	f.s.T().Helper()
	// A stale snapshot provider must be replaced by the release's provider choice.
	f.definition.Provider = &provider.Config{ID: ulid.Make()}
	snapshot, err := json.Marshal(f.definition)
	f.s.Require().NoError(err)
	release := storesuite.NewRelease()
	release.TaskID = f.association.Experiment.TaskID
	release.ExperimentID = ulid.NullULID{ULID: f.association.Experiment.ID, Valid: true}
	release.ProviderID = ulid.NullULID{ULID: f.s.Provider.ID, Valid: true}
	release.Horizon = fields.JSONB(snapshot)
	f.s.Require().NoError(f.s.Store.CreateRelease(f.s.Context(), release))
	tsk, err := release.HorizonTask()
	f.s.Require().NoError(err)
	f.s.Require().NoError(gyro.AddTask([]string{"release"}, tsk))
	f.prompt = "frozen input"
	return release
}

// requestRelease sends one request through the shared Horizon handler.
func (f *toolExecutionFixture) requestRelease() *httptest.ResponseRecorder {
	f.s.T().Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/release", strings.NewReader(`{"context":{"context":"frozen input"}}`))
	req.Header.Set("Content-Type", "application/json")
	gyro.HandleHTTP(rec, req)
	return rec
}

// assertToolUsage checks that dispatch and accounting each happened once.
func (f *toolExecutionFixture) assertToolUsage(failures uint64) {
	f.s.T().Helper()
	integration, err := f.s.Store.RetrieveIntegration(f.s.Context(), f.client.serverID)
	f.s.Require().NoError(err)
	usage, err := f.s.Store.RetrieveUsage(f.s.Context(), integration.UsageID.ULID)
	f.s.Require().NoError(err)
	f.s.Require().Equal(uint64(1), usage.Invocations)
	f.s.Require().Equal(failures, usage.Errors)
	f.s.Require().Equal(1, f.client.calls)
}

// loopToolClient checks remote dispatch without making network requests.
type loopToolClient struct {
	t        *testing.T
	serverID mcp.ServerID
	calls    int
	err      error
}

// NewToolClient accepts only the selected integration.
func (c *loopToolClient) NewToolClient(_ context.Context, id mcp.ServerID) (mcp.ToolClient, error) {
	require.Equal(c.t, c.serverID, id)
	return c, nil
}

// ExecuteTool checks that aliases resolve to the original tool name and arguments.
func (c *loopToolClient) ExecuteTool(_ context.Context, name string, args json.RawMessage) (mcp.ToolResult, error) {
	c.calls++
	require.Equal(c.t, "lookup", name)
	require.JSONEq(c.t, `{"query":"frozen"}`, string(args))
	return mcp.ToolResult{Text: []string{"found"}}, c.err
}
