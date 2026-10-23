package compass_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/compass"
	"go.rtnl.ai/horizon/task"
	"go.rtnl.ai/x/mime"
)

// Verifies every Compass operation decodes the generated output rather than the
// surrounding Horizon execution envelope, comparing complete golden responses.
func TestHorizonResponses(t *testing.T) {
	tests := []struct {
		name   string
		path   string
		golden string
		invoke func(compass.Client) (any, error)
	}{
		// Domain extraction must preserve every generated field.
		{
			name: "domain", path: "/api/compass/domain-extraction",
			golden: `{"domain":"Veterinary Services","name":"Appointment Assistant","description":"Schedules appointments.","document":"A veterinary clinic."}`,
			invoke: func(c compass.Client) (any, error) {
				return c.GenerateDomain(context.Background(), &compass.GenerateDomainRequest{Document: "A veterinary clinic."})
			},
		},
		// Agent previews include nested KPIs and end-user lists.
		{
			name: "agent preview", path: "/api/compass/define-business-objective",
			golden: `{"objectives":"Reduce missed appointments","status":"Proposed","kpis":[{"criteria":"Attendance","status":"Pending"}],"end_users":["Receptionists"],"name":"Appointment Assistant","description":"Sends reminders."}`,
			invoke: func(c compass.Client) (any, error) {
				return c.GenerateAgentPreview(context.Background(), &compass.GenerateAgentPreviewRequest{})
			},
		},
		// Task generation must retain nested metrics, not return an empty task list.
		{
			name: "tasks and metrics", path: "/api/compass/create-tasks-and-metrics",
			golden: `{"tasks":[{"task":"Send reminders","taskDescription":"Remind owners","metrics":[{"name":"Accuracy","description":"Correct appointment","scoring":"binary"}]}]}`,
			invoke: func(c compass.Client) (any, error) {
				return c.GenerateTasksAndMetrics(context.Background(), &compass.GenerateTasksAndMetricsRequest{})
			},
		},
		// Test-case generation must preserve both the examples and pane selection.
		{
			name: "test cases", path: "/api/compass/test-case-generation",
			golden: `{"test_cases":[{"name":"Upcoming appointment","testCase":"An appointment tomorrow"}],"pane":2}`,
			invoke: func(c compass.Client) (any, error) {
				return c.GenerateTestCases(context.Background(), &compass.GenerateTestCasesRequest{})
			},
		},
		// Experiment generation must preserve prompts, model selection, and metadata.
		{
			name: "experiments", path: "/api/compass/experimentation",
			golden: `{"name":"Baseline","inputType":"text/plain","outputType":"text/plain","systemPrompt":"Be helpful.","userPrompt":"Send a reminder.","llmSelection":{"recommendedModel":"example/model","justification":"Suitable model"},"task_id":"00000000000000000000000000","token_count":12,"pane":3}`,
			invoke: func(c compass.Client) (any, error) {
				return c.GenerateExperiments(context.Background(), &compass.GenerateExperimentsRequest{})
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// Serve the actual Horizon output type, including execution metadata.
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				require.Equal(t, http.MethodPost, r.Method)
				require.Equal(t, tc.path, r.URL.Path)
				w.Header().Set("Content-Type", "application/json")
				require.NoError(t, json.NewEncoder(w).Encode(&task.Output{
					Output: json.RawMessage(tc.golden), Outcome: task.OutcomeSucceeded,
					MimeType: mime.ApplicationSchemaJSON, Usage: task.Usage{Invocations: 1},
				}))
			}))
			t.Cleanup(server.Close)
			client, err := compass.New(server.URL, compass.WithClient(server.Client()))
			require.NoError(t, err)

			// Exercise the public operation and compare its complete serialized result.
			got, err := tc.invoke(client)
			require.NoError(t, err)
			encoded, err := json.Marshal(got)
			require.NoError(t, err)
			require.JSONEq(t, tc.golden, string(encoded))
		})
	}
}

// Verifies Compass request fields become Horizon template context, including
// nested business data and model lists rather than only simple string fields.
func TestHorizonRequestContext(t *testing.T) {
	// Define the complete context independently of Horizon's input envelope.
	const golden = `{"domain":"Veterinary Services","document":"A veterinary clinic.","task0":{"objectives":"Reduce missed appointments","status":"Proposed","kpis":[{"criteria":"Attendance","status":"Pending"}],"end_users":["Receptionists"]},"task1":{"task":"Send reminders","taskDescription":"Remind owners","metrics":[{"name":"Accuracy","description":"Correct appointment","scoring":"binary"}]},"llms":["example/model"]}`
	var request compass.GenerateExperimentsRequest
	require.NoError(t, json.Unmarshal([]byte(golden), &request))
	want := &compass.GenerateExperimentsResponse{Name: "Baseline"}

	// Decode exactly as Horizon does: top-level Compass fields would be ignored,
	// leaving Context nil even though the HTTP request itself is valid JSON.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var input task.Input
		require.NoError(t, json.NewDecoder(r.Body).Decode(&input))
		encoded, err := json.Marshal(input.Context)
		require.NoError(t, err)
		require.JSONEq(t, golden, string(encoded))

		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(&task.Output{
			Outcome: task.OutcomeSucceeded,
			Output:  want,
		}))
	}))
	t.Cleanup(server.Close)
	client, err := compass.New(server.URL, compass.WithClient(server.Client()))
	require.NoError(t, err)

	// Exercise the public operation through both request and response conversion.
	got, err := client.GenerateExperiments(context.Background(), &request)
	require.NoError(t, err)
	require.Equal(t, want, got)
}

// Verifies invalid execution results cannot silently become empty Compass responses.
func TestHorizonResponseErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		body string
		err  string
	}{
		// Failed executions must not expose partial output as a successful response.
		{"failed", `{"outcome":"failed","output":{"domain":"Partial"}}`, `unexpected Horizon task outcome: "failed"`},
		// Cancellation is also a terminal failure, even when output is present.
		{"cancelled", `{"outcome":"cancelled","output":{"domain":"Partial"}}`, `unexpected Horizon task outcome: "cancelled"`},
		// Direct legacy objects are rejected instead of silently decoding at the wrong level.
		{"legacy response", `{"domain":"Veterinary Services"}`, `unexpected Horizon task outcome: ""`},
		// An envelope without an outcome does not prove successful execution.
		{"missing outcome", `{"output":{"domain":"Partial"}}`, `unexpected Horizon task outcome: ""`},
		// Horizon may omit output entirely; this must not decode into zero values.
		{"missing output", `{"outcome":"succeeded"}`, "Horizon task response is missing output"},
		// Explicit null is not a generated Compass response either.
		{"null output", `{"outcome":"succeeded","output":null}`, "Horizon task response is missing output"},
		// Plain-text output indicates a schema or fixture mismatch, not valid domain data.
		{"text output", `{"outcome":"succeeded","output":"Hello!"}`, "could not deserialize response data: json: cannot unmarshal string into Go value of type compass.GenerateDomainResponse"},
		// Invalid JSON must remain a parsing error.
		{"malformed JSON", `{"output":`, "could not deserialize response data: unexpected end of JSON input"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Return the invalid execution result with an otherwise successful HTTP status.
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, err := w.Write([]byte(tc.body))
				require.NoError(t, err)
			}))
			t.Cleanup(server.Close)
			client, err := compass.New(server.URL, compass.WithClient(server.Client()))
			require.NoError(t, err)

			// Exercise Do directly so retry aggregation does not obscure decoding errors.
			req, err := http.NewRequest(http.MethodPost, server.URL+"/api/compass/domain-extraction", nil)
			require.NoError(t, err)
			var got *compass.GenerateDomainResponse
			_, err = client.(*compass.Compassv1).Do(req, &got, true)
			require.EqualError(t, err, tc.err)
		})
	}
}
