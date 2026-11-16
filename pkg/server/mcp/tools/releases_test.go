package tools_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	blobmock "go.rtnl.ai/endeavor/pkg/blobs/mock"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/endeavor/pkg/server/mcp/tools"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	tidalstore "go.rtnl.ai/tidal/store"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/mime"
	"go.rtnl.ai/x/semver"
)

// Confirms the MCP list call resolves its selectors and returns the requested page.
func TestListTool(t *testing.T) {
	// Stub selector lookups and return one release from the resulting query.
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	environmentID := ulid.Make()
	taskID, releaseID := ulid.Make(), ulid.Make()
	backend.OnTaskExists = func(arg sql.NamedArg) (ulid.ULID, error) {
		require.Equal(t, sql.Named("slug", "task"), arg)
		return taskID, nil
	}
	backend.OnEnvironmentExists = func(arg sql.NamedArg) (ulid.ULID, error) {
		require.Equal(t, sql.Named("id", environmentID), arg)
		return environmentID, nil
	}
	backend.OnListReleases = func(got filter.ListFilter) (tidal.Cursor[*models.Release], error) {
		query := &api.ReleaseListQuery{TaskID: taskID, EnvironmentID: environmentID}
		query.PageSize, query.Offset = 10, 5
		want := query.Filter("-created")
		require.Equal(t, want.Clause(), got.Clause())
		require.Equal(t, want.Params(), got.Params())
		return &releaseCursor{
			Cursor: tidalstore.Empty[*models.Release](nil),
			releases: []*models.Release{{
				BaseModel:     tidal.BaseModel{ID: releaseID},
				TaskID:        taskID,
				EnvironmentID: environmentID,
				Version:       semver.MustParse("1.2.3"),
			}},
		}, nil
	}

	// Exercise both selector forms with non-default pagination.
	arguments, err := json.Marshal(tools.ListReleasesInput{
		Task: "task", Environment: environmentID.String(), PageSize: 10, Offset: 5,
	})
	require.NoError(t, err)
	result, err := tools.ListReleasesTool(st).Handler(context.Background(), arguments)
	require.NoError(t, err)

	// Verify the tool returns the release and page envelope.
	var out api.ReleaseList
	require.NoError(t, json.Unmarshal(result, &out))
	require.NotNil(t, out.Page)
	require.Len(t, out.Releases, 1)
	require.Equal(t, releaseID, out.Releases[0].ID)
	require.Equal(t, taskID, out.Releases[0].TaskID)
	require.Equal(t, environmentID, out.Releases[0].EnvironmentID)
}

// Confirms valid IDs reach storage and malformed IDs are rejected at the MCP boundary.
func TestGetTool(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	id := ulid.Make()
	lookupCalls := 0
	backend.OnRetrieveRelease = func(got ulid.ULID) (*models.Release, error) {
		lookupCalls++
		require.Equal(t, id, got)
		release := releaseModel(id)
		return release, nil
	}

	t.Run("valid ID", func(t *testing.T) {
		// The MCP string argument should reach storage as a typed ULID.
		result, err := tools.GetReleaseTool(st).Handler(context.Background(), json.RawMessage(`{"release_id":"`+id.String()+`"}`))
		require.NoError(t, err)
		var out api.Release
		require.NoError(t, json.Unmarshal(result, &out))
		require.Equal(t, id, out.ID)
		require.NotNil(t, out.Task)
		require.Equal(t, 1, lookupCalls)
	})

	t.Run("invalid ID", func(t *testing.T) {
		// Invalid transport IDs must be rejected before another store lookup.
		_, err := tools.GetReleaseTool(st).Handler(context.Background(), json.RawMessage(`{"release_id":"not-a-ulid"}`))
		require.ErrorContains(t, err, "release_id")
		require.Equal(t, 1, lookupCalls)
	})
}

// Confirms the MCP create call leaves its release created but undeployed.
func TestCreateTool(t *testing.T) {
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	defer st.Close()

	// Supply the experiment records needed to create a release snapshot.
	taskID, experimentID, environmentID := ulid.Make(), ulid.Make(), ulid.Make()
	backend.OnTaskExists = func(sql.NamedArg) (ulid.ULID, error) { return taskID, nil }
	backend.OnEnvironmentExists = func(sql.NamedArg) (ulid.ULID, error) { return environmentID, nil }
	backend.OnRetrieveExperiment = func(sql.NamedArg) (*models.Experiment, error) {
		return &models.Experiment{
			BaseModel: tidal.BaseModel{ID: experimentID}, TaskID: taskID,
			Task: &models.Task{Slug: "task", Name: "Task"}, Model: &models.Model{Slug: "provider/model"},
			InputModality: modality.Text, OutputModality: modality.Text,
		}, nil
	}

	// Capture the created release identity and whether it was persisted as staged.
	var staged bool
	var createdReleaseID ulid.ULID
	backend.OnCreateRelease = func(release *models.Release) error {
		staged = !release.DeployedOn.Valid
		createdReleaseID = ulid.Make()
		release.ID = createdReleaseID
		return nil
	}

	// Call through the MCP handler and inspect its response and persisted state.
	arguments, err := json.Marshal(api.ReleaseCreate{
		Task: taskID.String(), Experiment: experimentID.String(),
		Environments: []string{environmentID.String()}, Version: "1.2.3",
	})
	require.NoError(t, err)
	result, err := tools.CreateReleaseTool(st).Handler(context.Background(), arguments)
	require.NoError(t, err)

	var out api.ReleaseList
	require.NoError(t, json.Unmarshal(result, &out))
	require.Len(t, out.Releases, 1)
	require.Equal(t, createdReleaseID, out.Releases[0].ID)
	require.Equal(t, taskID, out.Releases[0].TaskID)
	require.Equal(t, environmentID, out.Releases[0].EnvironmentID)
	require.Equal(t, "1.2.3", out.Releases[0].Version.String())
	require.True(t, staged)
}

// Confirms a stored media ID is attached to an MCP release call.
func TestCallTool(t *testing.T) {
	// Capture the attachment in the HTTP handler and assert it after the call.
	captured := make(chan capturedReleaseCall, 1)
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured <- readReleaseCall(r)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"output":"called"}`))
	}))
	t.Cleanup(endpoint.Close)

	// Provide a live release, its stored media record, and the corresponding blob bytes.
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })
	releaseID, mediaID := ulid.Make(), ulid.Make()
	release := releaseModel(releaseID)
	release.DeployedOn = sql.NullTime{Time: time.Now(), Valid: true}
	backend.OnRetrieveRelease = func(got ulid.ULID) (*models.Release, error) {
		require.Equal(t, releaseID, got)
		return release, nil
	}
	backend.OnRetrieveMedia = func(got ulid.ULID) (*models.Media, error) {
		require.Equal(t, mediaID, got)
		return &models.Media{URI: "blob://image", Name: "image.png", ContentType: mime.Type("image/png")}, nil
	}
	blobStore := blobmock.New()
	blobStore.OnGet = func(context.Context, string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader("image bytes")), nil
	}

	// Exercise each accepted input shape through the registered tool handler.
	for _, tc := range []struct {
		name        string
		input       string
		attachments bool
	}{
		{name: "text only", input: "describe this"},
		{name: "attachments only", attachments: true},
		{name: "text and attachments", input: "describe this", attachments: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := tools.CallReleaseInput{ReleaseID: releaseID.String(), Input: tc.input}
			if tc.attachments {
				in.Attachments = []string{mediaID.String()}
			}
			// Send each payload through the public tool handler.
			arguments, err := json.Marshal(in)
			require.NoError(t, err)

			var result []byte
			err = endpoints.WithBaseURL(endpoint.URL+"/api", func() error {
				result, err = tools.CallReleaseTool(st, blobStore).Handler(context.Background(), arguments)
				return err
			})
			require.NoError(t, err)

			// Verify the response and the multipart data for this payload.
			var out api.ReleaseTestResponse
			require.NoError(t, json.Unmarshal(result, &out))
			require.Equal(t, "called", out.OutputText)
			got := <-captured
			require.NoError(t, got.err)
			require.Equal(t, tc.input, got.input)
			if tc.attachments {
				require.Equal(t, "image.png", got.filename)
				require.Equal(t, "image/png", got.contentType)
				require.Equal(t, "image bytes", string(got.body))
			}
		})
	}
}

// Confirms missing and whitespace-only payloads are rejected by the handler.
func TestCallReleaseToolRequiresInputOrAttachments(t *testing.T) {
	tool := tools.CallReleaseTool(nil, nil)
	releaseID := ulid.Make().String()

	// Invalid payloads fail before the handler needs a store or release endpoint.
	for _, tc := range []struct {
		name      string
		arguments string
	}{
		{name: "missing input and attachments", arguments: `{"release_id":"` + releaseID + `"}`},
		{name: "whitespace input", arguments: `{"release_id":"` + releaseID + `","input":" \t "}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tool.Handler(context.Background(), json.RawMessage(tc.arguments))
			require.ErrorContains(t, err, "input or at least one attachment is required")
			toolErr, ok := err.(*tools.ToolError)
			require.True(t, ok)
			require.Equal(t, tools.OutcomeInvalidArgs, toolErr.Outcome())
			require.Equal(t, tools.CategoryInvalidValue, toolErr.Category())
		})
	}
}

// Builds the minimal stored release needed by the MCP tool tests.
func releaseModel(id ulid.ULID) *models.Release {
	return &models.Release{
		BaseModel: tidal.BaseModel{ID: id},
		TaskID:    ulid.Make(), Task: &models.Task{Slug: "task", Agent: &models.Agent{Slug: "agent"}},
		EnvironmentID: ulid.Make(), Environment: &models.Environment{Slug: "test"},
		Version: semver.MustParse("1.0.0"),
	}
}

// capturedReleaseCall holds the attachment fields read by the local endpoint.
type capturedReleaseCall struct {
	input       string
	filename    string
	contentType string
	body        []byte
	err         error
}

// releaseCursor returns fixture records while delegating unused cursor methods.
type releaseCursor struct {
	tidal.Cursor[*models.Release]
	releases []*models.Release
}

// List returns the fixture rows instead of the embedded empty cursor's rows.
func (c *releaseCursor) List() ([]*models.Release, error) {
	return c.releases, nil
}

// readReleaseCall captures multipart data without assertions in the HTTP handler goroutine.
func readReleaseCall(r *http.Request) capturedReleaseCall {
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		return capturedReleaseCall{err: err}
	}
	defer r.MultipartForm.RemoveAll()
	call := capturedReleaseCall{}
	if context := r.FormValue("context"); context != "" {
		if err := json.Unmarshal([]byte(context), &call.input); err != nil {
			return capturedReleaseCall{err: err}
		}
	}
	if len(r.MultipartForm.File["attachments"]) == 0 {
		return call
	}

	file, header, err := r.FormFile("attachments")
	if err != nil {
		return capturedReleaseCall{err: err}
	}
	defer file.Close()
	call.filename = header.Filename
	call.contentType = header.Header.Get("Content-Type")
	call.body, call.err = io.ReadAll(file)
	return call
}
