package server_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/render"
	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/store/suite"
	"go.rtnl.ai/endeavor/pkg/web"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/radish/status"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	tstore "go.rtnl.ai/tidal/store"
	"go.rtnl.ai/ulid"
)

// TestExperimentSchedulingTransition verifies only the initial Draft-to-Ready
// transition schedules experiment work; later edits cannot enqueue duplicate runs.
func TestExperimentSchedulingTransition(t *testing.T) {
	tests := []struct {
		name     string
		previous enum.ExperimentStatus
		current  enum.ExperimentStatus
		expected bool
	}{
		{
			name:     "draft becomes ready",
			previous: enum.ExperimentStatusDraft,
			current:  enum.ExperimentStatusReady,
			expected: true,
		},
		{
			name:     "already ready",
			previous: enum.ExperimentStatusReady,
			current:  enum.ExperimentStatusReady,
			expected: false,
		},
		{
			name:     "draft remains draft",
			previous: enum.ExperimentStatusDraft,
			current:  enum.ExperimentStatusDraft,
			expected: false,
		},
		{
			name:     "active edit",
			previous: enum.ExperimentStatusActive,
			current:  enum.ExperimentStatusActive,
			expected: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actual := server.ShouldScheduleExperimentForTest(test.previous, test.current)
			require.Equal(t, test.expected, actual)
		})
	}
}

// TestExperimentStatusIsPolling verifies ready and active keep the status
// poller running while terminal statuses stop it.
func TestExperimentStatusIsPolling(t *testing.T) {
	tests := []struct {
		status   enum.ExperimentStatus
		expected bool
	}{
		{status: enum.ExperimentStatusUnknown, expected: false},
		{status: enum.ExperimentStatusDraft, expected: false},
		{status: enum.ExperimentStatusReady, expected: true},
		{status: enum.ExperimentStatusActive, expected: true},
		{status: enum.ExperimentStatusReview, expected: false},
		{status: enum.ExperimentStatusCompleted, expected: false},
		{status: enum.ExperimentStatusError, expected: false},
		{status: enum.ExperimentStatusArchived, expected: false},
	}

	for _, test := range tests {
		t.Run(test.status.String(), func(t *testing.T) {
			require.Equal(t, test.expected, server.ExperimentStatusIsPollingForTest(test.status))
		})
	}
}

// Ensures the experiment status poller returns 200 while generations are
// pending and 286 with an experiment-updated trigger when polling should stop.
func TestExperimentStatus(t *testing.T) {
	t.Cleanup(config.Reset)
	require.NoError(t, config.Set(conftest.Config()))
	gin.SetMode(gin.TestMode)

	htmlRender, err := web.NewRender(web.Templates())
	require.NoError(t, err)

	experimentID := suite.ExperimentID
	pollerID := `id="experiment-status-poll-` + experimentID.String() + `"`

	for _, tc := range []struct {
		name       string
		status     enum.ExperimentStatus
		code       int
		trigger    string
		polling    bool
		alertClass string
	}{
		{
			name:       "Ready",
			status:     enum.ExperimentStatusReady,
			code:       http.StatusOK,
			polling:    true,
			alertClass: "alert-info",
		},
		{
			name:       "Active",
			status:     enum.ExperimentStatusActive,
			code:       http.StatusOK,
			polling:    true,
			alertClass: "alert-info",
		},
		{
			name:    "Review",
			status:  enum.ExperimentStatusReview,
			code:    htmx.StatusCancelPolling,
			trigger: "experiment-updated",
		},
		{
			name:    "Completed",
			status:  enum.ExperimentStatusCompleted,
			code:    htmx.StatusCancelPolling,
			trigger: "experiment-updated",
		},
		{
			name:       "Error",
			status:     enum.ExperimentStatusError,
			code:       htmx.StatusCancelPolling,
			trigger:    "experiment-updated",
			alertClass: "alert-danger",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			st, backend, err := store.OpenMock("mock:///")
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, st.Close()) })

			backend.OnRetrieveExperiment = func(sql.NamedArg) (*models.Experiment, error) {
				experiment := suite.NewExperiment()
				experiment.ID = experimentID
				experiment.Status = tc.status
				return experiment, nil
			}

			req := httptest.NewRequest(http.MethodGet, "/v2/experiments/"+experimentID.String()+"/status", nil)
			req.Header.Set("HX-Request", "true")
			req.Header.Set("Accept", "text/html")
			rec := httptest.NewRecorder()
			ctx, engine := gin.CreateTestContext(rec)
			engine.HTMLRender = htmlRender
			ctx.Request = req
			ctx.Params = gin.Params{{Key: "id", Value: experimentID.String()}}

			herr := server.NewHandlerTestServer(st, nil).ExperimentStatus(context.Background(), ctx)
			require.Nil(t, herr)
			require.Equal(t, tc.code, rec.Code)
			require.Equal(t, tc.trigger, rec.Header().Get("HX-Trigger"))

			body := rec.Body.String()
			require.Equal(t, 1, strings.Count(body, pollerID), "status response must contain exactly one poller")
			require.Contains(t, body, `id="experiment-status-alerts-`+experimentID.String()+`" hx-swap-oob="innerHTML"`)
			require.Contains(t, body, `id="experiment-status-`+experimentID.String()+`"`)
			if tc.polling {
				require.Contains(t, body, `hx-trigger="every 2s"`)
				require.Contains(t, body, `hx-swap="outerHTML"`)
			} else {
				require.NotContains(t, body, `hx-trigger="every 2s"`)
			}
			if tc.alertClass != "" {
				require.Contains(t, body, tc.alertClass)
			}
		})
	}
}

// Verifies PUT preserves the loaded 'draft' status when status is omitted or
// unknown.
func (s *ServerTestSuite) TestUpdateExperimentPreservesDraftStatus() {
	ctx := s.Context()

	// Create the experiment to try to PUT with an unknown status.
	experiment := suite.NewExperiment()
	require.NoError(s.T(), s.DBStore.CreateExperiment(ctx, experiment))
	before, err := s.DBStore.RetrieveExperiment(ctx, experiment.ID)
	require.NoError(s.T(), err)

	for _, tc := range []struct {
		name          string
		includeStatus bool
	}{
		{name: "omitted"},
		{name: "unknown", includeStatus: true},
	} {
		s.Run(tc.name, func() {
			// Prepare the unknown status for the PUT with name update to ensure
			// it was updated.
			body, err := json.Marshal(api.NewExperiment(before))
			require.NoError(s.T(), err)
			var payload map[string]json.RawMessage
			require.NoError(s.T(), json.Unmarshal(body, &payload))
			delete(payload, "id")
			delete(payload, "created")
			delete(payload, "modified")
			payload["name"] = json.RawMessage(`"Updated draft"`)
			payload["status"] = json.RawMessage(`"unknown"`)
			if !tc.includeStatus {
				delete(payload, "status")
			}
			body, err = json.Marshal(payload)
			require.NoError(s.T(), err)

			// PUT it
			response := s.RequestRaw(http.MethodPut, "/v2/experiments/"+experiment.ID.String(), "application/json", body, true)
			require.Equal(s.T(), http.StatusOK, response.Code, response.Body.String())
			after, err := s.DBStore.RetrieveExperiment(ctx, experiment.ID)
			require.NoError(s.T(), err)

			// The status should remain as 'draft'.
			require.Equal(s.T(), enum.ExperimentStatusDraft, after.Status)
			require.Equal(s.T(), "Updated draft", after.Name)
		})
	}
}

func (s *ServerTestSuite) TestDetachExperimentSchemas() {
	t := s.T()
	ctx := s.Context()
	inputSchema, outputSchema := suite.NewSchema(), suite.NewSchema()
	require.NoError(t, s.DBStore.CreateSchema(ctx, inputSchema))
	require.NoError(t, s.DBStore.CreateSchema(ctx, outputSchema))

	experiment := suite.NewExperiment()
	experiment.InputSchemaID = ulid.NullULID{ULID: inputSchema.ID, Valid: true}
	experiment.OutputSchemaID = ulid.NullULID{ULID: outputSchema.ID, Valid: true}
	require.NoError(t, s.DBStore.CreateExperiment(ctx, experiment))
	path := "/v2/experiments/" + experiment.ID.String()

	detachSchema := func(slot string) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPatch, path, strings.NewReader(`{"`+slot+`_schema_id":null}`))
		req.Header.Set("Authorization", "Bearer "+s.Token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "text/html")
		req.Header.Set(htmx.HXRequest, "true")
		req.Header.Set(htmx.HXTarget, slot+"SchemaDisplay")
		rec := httptest.NewRecorder()
		s.Srv.HTTPHandler().ServeHTTP(rec, req)

		// Verify the HTMX response supplies the empty dropzone, detach event, and status updates.
		require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
		require.Equal(t, "schema-detached", rec.Header().Get(htmx.HXTriggerAfterSwap))
		require.Contains(t, rec.Body.String(), `id="`+slot+`_schema_file"`)
		require.Contains(t, rec.Body.String(), `hx-target="#`+slot+`SchemaDisplay"`)
		require.Contains(t, rec.Body.String(), `id="prompts-status" hx-swap-oob="true"`)
		require.Contains(t, rec.Body.String(), `hx-swap-oob="innerHTML:#runExperimentBtnContainer"`)
	}

	detachSchema("output")
	afterOutputDetach, err := s.DBStore.RetrieveExperiment(ctx, experiment.ID)
	require.NoError(t, err)
	require.False(t, afterOutputDetach.OutputSchemaID.Valid)
	require.True(t, afterOutputDetach.InputSchemaID.Valid)
	require.Equal(t, inputSchema.ID, afterOutputDetach.InputSchemaID.ULID)

	detachSchema("input")
	afterInputDetach, err := s.DBStore.RetrieveExperiment(ctx, experiment.ID)
	require.NoError(t, err)
	require.False(t, afterInputDetach.InputSchemaID.Valid)
	require.False(t, afterInputDetach.OutputSchemaID.Valid)

	// Both schema records remain available after their experiment references are cleared.
	for _, schema := range []*models.Schema{inputSchema, outputSchema} {
		retained, err := s.DBStore.RetrieveSchema(ctx, schema.ID)
		require.NoError(t, err)
		require.Equal(t, schema.ID, retained.ID)
	}
}

// Verifies experiment testcase selection in the update experiment test cases
// API endpoint.
func (s *ServerTestSuite) TestUpdateExperimentTestCases() {
	t := s.T()
	ctx := s.Context()

	seed := func(t *testing.T) (*models.Experiment, *models.ExperimentTestCase) {
		t.Helper()
		experiment := suite.NewExperiment()
		require.NoError(t, s.DBStore.CreateExperiment(ctx, experiment))

		assignment := suite.NewExperimentTestCase()
		assignment.ExperimentID = experiment.ID
		assignment.GenerationID = ulid.NullULID{ULID: suite.GenerationID, Valid: true}
		assignment.Status = status.Succeeded
		require.NoError(t, s.DBStore.CreateExperimentTestCase(ctx, assignment))
		before, err := s.DBStore.RetrieveExperimentTestCase(ctx, experiment.ID, suite.TestCaseVersionID)
		require.NoError(t, err)
		return experiment, before
	}

	t.Run("rejects missing and null selections without changes", func(t *testing.T) {
		for _, test := range []struct {
			name string
			body string
		}{
			{name: "missing", body: `{}`},
			{name: "misspelled", body: `{"testcase_version_ids":["` + suite.TestCaseVersionID.String() + `"]}`},
			{name: "null selection", body: `{"test_case_version_ids":null}`},
			{name: "top-level null", body: `null`},
		} {
			t.Run(test.name, func(t *testing.T) {
				experiment, before := seed(t)
				path := "/v2/experiments/" + experiment.ID.String() + "/testcases"
				response := s.RequestRaw(http.MethodPost, path, "application/json", []byte(test.body), true)

				require.Equal(t, http.StatusUnprocessableEntity, response.Code, response.Body.String())
				after, err := s.DBStore.RetrieveExperimentTestCase(ctx, experiment.ID, suite.TestCaseVersionID)
				require.NoError(t, err)
				require.Equal(t, before, after)
			})
		}
	})
}

// Ensures that UpdateExperimentCapabilities updates the experiment's
// capabilities alone.
func (s *ServerTestSuite) TestUpdateExperimentCapabilities() {
	t := s.T()
	ctx := s.Context()

	before, err := s.DBStore.RetrieveExperiment(ctx, suite.ExperimentID)
	require.NoError(t, err)

	expected := *before
	expected.Capabilities = &models.ExperimentCapabilities{
		{Type: resource.IntegrationPrompt, ID: suite.MCPPromptID},
		{Type: resource.IntegrationResource, ID: suite.MCPResourceID},
		{Type: resource.IntegrationTool, ID: suite.MCPToolID},
	}

	caps := api.ExperimentCapabilities{
		{Type: resource.IntegrationPrompt, ID: suite.MCPPromptID},
		{Type: resource.IntegrationResource, ID: suite.MCPResourceID},
		{Type: resource.IntegrationTool, ID: suite.MCPToolID},
	}
	body, err := json.Marshal(caps)
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(
		http.MethodPut,
		"/experiments/"+suite.ExperimentID.String()+"/capabilities",
		bytes.NewReader(body),
	)
	c.Request.Header.Set("Content-Type", "application/json")
	c.Params = gin.Params{{Key: "id", Value: suite.ExperimentID.String()}}

	// Timestamps are persisted at millisecond precision; sleep so the updated
	// timestamp is after the original.
	time.Sleep(2 * time.Millisecond)
	require.Nil(t, s.Srv.UpdateExperimentCapabilities(ctx, c))

	after, err := s.DBStore.RetrieveExperiment(ctx, suite.ExperimentID)
	require.NoError(t, err)
	// Ensure the timestamp was changed, then update it so the full comparison works.
	require.True(t, after.Modified.Time().After(before.Modified.Time()))
	expected.Modified = after.Modified
	require.Equal(t, expected, *after)

}

// Verifies experiment horizon options resolve agent filters through Tasks and
// constrain results to exportable final states.
func TestListExperimentHorizonOptionsAppliesFilters(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })

	var received filter.ListFilter
	backend.OnListTasks = func(filter.ListFilter) (tidal.Cursor[*models.Task], error) {
		return tstore.Empty[*models.Task](nil), nil
	}
	backend.OnListExperiments = func(f filter.ListFilter) (tidal.Cursor[*models.Experiment], error) {
		received = f
		return tstore.Empty[*models.Experiment](nil), nil
	}

	query := url.Values{
		"agent_ids":       []string{ulid.Make().String()},
		"task_ids":        []string{ulid.Make().String()},
		"status":          []string{"draft"},
		"created_after":   []string{"2026-01-01T00:00:00Z"},
		"modified_before": []string{"2026-02-01T00:00:00Z"},
	}
	req := httptest.NewRequest(http.MethodGet, "/v2/experiments/horizon/export?"+query.Encode(), nil)
	req.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	ctx, engine := gin.CreateTestContext(rec)
	engine.HTMLRender = testHTMLRender{}
	ctx.Request = req

	herr := server.NewHandlerTestServer(st, nil).ListExperimentHorizonOptions(context.Background(), ctx)

	require.Nil(t, herr)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, received.Clause(), "task_id IN")
	require.Contains(t, received.Clause(), "status IN")
	require.Contains(t, received.Clause(), "created >=")
	require.Contains(t, received.Clause(), "modified <=")
}

// Verifies an empty experiment result renders successfully without requiring
// a second database lookup.
func TestListExperimentHorizonOptionsEmpty(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })
	backend.OnListExperiments = func(filter.ListFilter) (tidal.Cursor[*models.Experiment], error) {
		return tstore.Empty[*models.Experiment](nil), nil
	}

	req := httptest.NewRequest(http.MethodGet, "/v2/experiments/horizon/export", nil)
	req.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	ctx, engine := gin.CreateTestContext(rec)
	engine.HTMLRender = testHTMLRender{}
	ctx.Request = req

	herr := server.NewHandlerTestServer(st, nil).ListExperimentHorizonOptions(context.Background(), ctx)

	require.Nil(t, herr)
	require.Equal(t, http.StatusOK, rec.Code)
}

type testHTMLRender struct{}

func (testHTMLRender) Instance(_ string, _ any) render.Render {
	return render.Data{ContentType: "text/html; charset=utf-8", Data: []byte("ok")}
}
