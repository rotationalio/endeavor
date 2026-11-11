package server_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"html/template"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/server"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/gimlet"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/semver"
)

// Verifies the HTTP handler forwards browser input and attachments, negotiates output, and reports endpoint failures.
func TestReleaseCallHTTP(t *testing.T) {
	const (
		input        = "Summarize \"quoted input\"\nwithout losing this newline."
		output       = "Horizon says <ready>"
		templateName = "release-test.html"
	)

	attachments := []releaseCallAttachment{
		{name: "notes.txt", contentType: binding.MIMEPlain, data: []byte("first attachment\n\"quoted\"")},
		{name: "payload.bin", contentType: "application/octet-stream", data: []byte{0, 1, 2, 0xff, '\n'}},
	}

	for _, test := range []struct {
		name           string
		accept         string
		endpointStatus int
		wantOutput     string
		wantError      string
	}{
		{
			name:           "JSON response",
			accept:         binding.MIMEJSON,
			endpointStatus: http.StatusOK,
			wantOutput:     output,
		},
		{
			name:           "HTML response",
			accept:         binding.MIMEHTML,
			endpointStatus: http.StatusOK,
			wantOutput:     output,
		},
		{
			name:           "downstream failure",
			accept:         binding.MIMEJSON,
			endpointStatus: http.StatusServiceUnavailable,
			wantError:      "endpoint returned unexpected status: 503 Service Unavailable",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			endpointURL, requests := startReleaseCallEndpoint(t, test.endpointStatus)
			st, releaseID := openDeployedRelease(t)
			handler := newReleaseCallHTTPHandler(t, st, templateName)
			request := newReleaseCallHTTPRequest(t, releaseID, test.accept, input, attachments)
			recorder := httptest.NewRecorder()

			err := endpoints.WithBaseURL(endpointURL, func() error {
				handler.ServeHTTP(recorder, request)
				return nil
			})
			require.NoError(t, err)

			assertReleaseCallHTTPResponse(t, recorder, test.accept, test.wantOutput, test.wantError)
			assertForwardedReleaseCall(t, <-requests, endpointURL, input, attachments)
		})
	}
}

// Describes one file in the browser's multipart request.
type releaseCallAttachment struct {
	name        string
	contentType string
	data        []byte
}

// Holds the wire request received by the fake endpoint.
type capturedReleaseRequest struct {
	method  string
	header  http.Header
	body    []byte
	readErr error
}

// Starts a fake deployed endpoint that captures one request and returns a Horizon-style response.
func startReleaseCallEndpoint(t *testing.T, status int) (string, <-chan capturedReleaseRequest) {
	t.Helper()

	// Buffer the handoff because the test reads it after the client receives a response.
	requests := make(chan capturedReleaseRequest, 1)
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		requests <- capturedReleaseRequest{
			method: r.Method, header: r.Header.Clone(), body: body, readErr: err,
		}

		// Match the release endpoint response format expected by the handler.
		w.Header().Set("Content-Type", binding.MIMEJSON)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, `{"output":"Horizon says <ready>"}`)
	}))
	t.Cleanup(endpoint.Close)
	return endpoint.URL, requests
}

// Supplies the live release record required by the HTTP handler.
func openDeployedRelease(t *testing.T) (*store.Store, ulid.ULID) {
	t.Helper()

	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, st.Close()) })

	// Return a release with a live endpoint and the fields used by the handler.
	releaseID := ulid.Make()
	backend.OnRetrieveRelease = func(id ulid.ULID) (*models.Release, error) {
		require.Equal(t, releaseID, id)
		return &models.Release{
			BaseModel:   tidal.BaseModel{ID: releaseID},
			TaskID:      ulid.Make(),
			Task:        &models.Task{Slug: "summarize", Agent: &models.Agent{Slug: "assistant"}},
			Environment: &models.Environment{Slug: "production"},
			Version:     semver.MustParse("1.2.3"),
			DeployedOn:  sql.NullTime{Time: time.Now(), Valid: true},
		}, nil
	}
	return st, releaseID
}

// Registers the real release handler with its minimal test template.
func newReleaseCallHTTPHandler(t *testing.T, st *store.Store, templateName string) *gin.Engine {
	t.Helper()

	s := server.NewHandlerTestServer(st, nil)
	engine := gin.New()

	// Render only the fields this test checks in the negotiated HTML response.
	engine.SetHTMLTemplate(template.Must(template.New(templateName).Parse(
		`{{with .APIData}}<output>{{.OutputText}}</output><p>{{.Error}}</p>{{end}}`,
	)))
	engine.POST("/releases/:id/test", func(c *gin.Context) {
		gimlet.Set(c, gimlet.KeyAccessToken, "test-token")
	}, server.Handler("api.v2.release.test", s.TestRelease(templateName)))
	return engine
}

// Builds the browser-style multipart request sent to the handler.
func newReleaseCallHTTPRequest(t *testing.T, releaseID ulid.ULID, accept, input string, attachments []releaseCallAttachment) *http.Request {
	t.Helper()

	// Encode the text field and each file with its own content type.
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	require.NoError(t, writer.WriteField("input", input))
	for _, attachment := range attachments {
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", mime.FormatMediaType("form-data", map[string]string{
			"name": "attachments", "filename": attachment.name,
		}))
		header.Set("Content-Type", attachment.contentType)
		part, err := writer.CreatePart(header)
		require.NoError(t, err)
		_, err = part.Write(attachment.data)
		require.NoError(t, err)
	}
	require.NoError(t, writer.Close())

	// Apply the route and negotiation headers after finishing the multipart body.
	request := httptest.NewRequest(http.MethodPost, "/releases/"+releaseID.String()+"/test", body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Accept", accept)
	return request
}

// Checks the UI-facing status and negotiated body.
func assertReleaseCallHTTPResponse(t *testing.T, recorder *httptest.ResponseRecorder, accept, output, responseError string) {
	t.Helper()

	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	// HTML uses the template; JSON exposes the typed release-test response.
	if accept == binding.MIMEHTML {
		require.Contains(t, recorder.Header().Get("Content-Type"), binding.MIMEHTML)
		require.Equal(t, "<output>Horizon says &lt;ready&gt;</output><p></p>", recorder.Body.String())
		return
	}

	require.Contains(t, recorder.Header().Get("Content-Type"), binding.MIMEJSON)
	var response api.ReleaseTestResponse
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &response))
	require.Equal(t, output, response.OutputText)
	require.Equal(t, responseError, response.Error)
}

// Checks credentials and multipart content at the deployed endpoint.
func assertForwardedReleaseCall(t *testing.T, captured capturedReleaseRequest, endpointURL, input string, attachments []releaseCallAttachment) {
	t.Helper()

	require.NoError(t, captured.readErr)
	require.Equal(t, http.MethodPost, captured.method)
	require.Equal(t, "Bearer test-token", captured.header.Get("Authorization"))

	// Parse the captured wire body as a request so file metadata and bytes are verified together.
	forwarded := httptest.NewRequest(http.MethodPost, endpointURL, bytes.NewReader(captured.body))
	forwarded.Header = captured.header
	require.NoError(t, forwarded.ParseMultipartForm(1<<20))
	t.Cleanup(func() { require.NoError(t, forwarded.MultipartForm.RemoveAll()) })

	// The context field is JSON encoded; attachment files should retain their input order and contents.
	var contextInput string
	require.NoError(t, json.Unmarshal([]byte(forwarded.FormValue("context")), &contextInput))
	require.Equal(t, input, contextInput)
	files := forwarded.MultipartForm.File["attachments"]
	require.Len(t, files, len(attachments))
	for i, file := range files {
		require.Equal(t, attachments[i].name, file.Filename)
		require.Equal(t, attachments[i].contentType, file.Header.Get("Content-Type"))
		reader, err := file.Open()
		require.NoError(t, err)
		data, readErr := io.ReadAll(reader)
		closeErr := reader.Close()
		require.NoError(t, readErr)
		require.NoError(t, closeErr)
		require.Equal(t, attachments[i].data, data)
	}
}
