package server

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"text/template"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/web"
)

const docsProductBlurb = "Endeavor is an AI accountability platform for prototyping, testing, and deploying trusted, purpose-built agents."

// Verify openapi.json and openapi.yaml templates substitute Version and Title.
func TestOpenAPITemplatesRenderVersionAndTitle(t *testing.T) {
	// Setup: load embedded spec templates the same way OpenAPI() does.
	files, err := fs.Sub(web.Templates(), "docs/openapi")
	require.NoError(t, err)

	templates, err := template.ParseFS(files, "*.json", "*.yaml")
	require.NoError(t, err)

	data := map[string]string{
		keyVersion: "9.9.9-test",
		keyOrigin:  "http://example.test",
		keyTitle:   "Endeavor API Docs",
	}

	for _, name := range []string{"openapi.json", "openapi.yaml"} {
		t.Run(name, func(t *testing.T) {
			// Action: render the template with known placeholder values.
			var buf strings.Builder
			require.NoError(t, templates.ExecuteTemplate(&buf, name, data))

			out := buf.String()

			// Assertion: substituted values appear and no raw Go template syntax remains.
			require.Contains(t, out, "9.9.9-test")
			require.Contains(t, out, "Endeavor API Docs")
			require.Contains(t, out, docsProductBlurb)
			require.NotContains(t, out, "{{ .Version }}")
			require.NotContains(t, out, "{{ .Title }}")

			// Assertion (json only): output is valid OpenAPI JSON with info fields set.
			if name == "openapi.json" {
				var spec struct {
					Info struct {
						Title       string `json:"title"`
						Version     string `json:"version"`
						Summary     string `json:"summary"`
						Description string `json:"description"`
					} `json:"info"`
				}
				require.NoError(t, json.Unmarshal([]byte(out), &spec))
				require.Equal(t, "9.9.9-test", spec.Info.Version)
				require.Equal(t, "Endeavor API Docs", spec.Info.Title)
				require.Equal(t, docsProductBlurb, spec.Info.Summary)
				require.Equal(t, docsProductBlurb, spec.Info.Description)
			}
		})
	}
}

// Verify the HTTP handler serves a rendered spec, not raw template text.
func TestOpenAPIHandlerServesRenderedJSON(t *testing.T) {
	// Setup: minimal server with docs config, gin test context, and request for openapi.json.
	gin.SetMode(gin.TestMode)

	conf := config.Config{
		Origin:   "http://localhost:8000",
		DocsName: "Endeavor API Docs",
	}
	srv := &Server{conf: conf}

	rec := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(rec)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/v2/docs/openapi.json", nil)
	ctx.Params = gin.Params{{Key: "ext", Value: "json"}}

	// Action: invoke the OpenAPI handler.
	srv.OpenAPI()(ctx)

	// Assertion: 200 response with live version/title and hardcoded description.
	require.Equal(t, http.StatusOK, rec.Code)
	require.Contains(t, rec.Body.String(), pkg.Version(false))
	require.Contains(t, rec.Body.String(), conf.DocsName)
	require.Contains(t, rec.Body.String(), docsProductBlurb)
	require.NotContains(t, rec.Body.String(), "{{ .Version }}")
	require.NotContains(t, rec.Body.String(), "{{ .Title }}")
}

// Verify the docs HTML page injects Title for the sidebar label.
func TestAPIDocsHTMLRendersTitleLabel(t *testing.T) {
	t.Skip("HORIZON REFACTOR")
	// Setup: gin HTML renderer and docs page template data.
	gin.SetMode(gin.TestMode)

	conf := conftest.Config()
	conf.DocsName = "Endeavor API Docs"
	require.NoError(t, config.Set(conf))

	render, err := web.NewRender(web.Templates())
	require.NoError(t, err)

	rec := httptest.NewRecorder()

	// Action: render openapi.html the same way APIDocs does.
	require.NoError(t, render.Instance("docs/openapi/openapi.html", gin.H{
		keyTitle: "Endeavor API Docs",
	}).Render(rec))

	out := rec.Body.String()

	// Assertion: Title is on the mount node; script reads dataset, not Go template syntax.
	require.Contains(t, out, `data-docs-label="Endeavor API Docs"`)
	require.Contains(t, out, "url: '/v2/docs/openapi.json'")
	require.Contains(t, out, "dataset.docsLabel")
	require.Contains(t, out, "endeavor-home-link")
	require.Contains(t, out, "onLoaded:")
	require.NotContains(t, out, "{{ .Title }}")
	require.NotContains(t, out, "var docsLabel = {{")
}
