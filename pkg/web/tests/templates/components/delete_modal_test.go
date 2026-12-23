package components_test

import (
	"bytes"
	"html/template"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

func TestDeleteModal(t *testing.T) {
	// FuncMap registers all template helpers, including static, which reads the
	// app configuration during registration even though this modal only uses titlecase.
	conftest.InstallConfig(t, "")
	tmpl, err := template.New("delete.html").Funcs(new(web.Render).FuncMap()).
		ParseFS(web.Templates(), "components/modals/delete.html")
	require.NoError(t, err, "the shared delete confirmation template must parse")

	for _, tc := range []struct {
		name string
		refs []resource.Reference
	}{
		{name: "available"},
		{name: "blocked by references", refs: []resource.Reference{{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			data := scene.Scene{}.WithResource(resource.Task, "Example", "/v2/tasks/example", tc.refs...)
			require.NoError(t, tmpl.Execute(&output, data), "the delete confirmation must render")

			html := output.String()
			require.Contains(t, html, `id="deleteButton"`, "shared close handler must recognize the confirmation button")
			require.Contains(t, html, `hx-delete="/v2/tasks/example"`, "button must target the correct resource")
			require.Contains(t, html, `hx-disabled-elt="this"`, "button must disable during submission")

			if len(tc.refs) > 0 {
				require.Contains(t, html, " disabled", "delete button should be disabled when resource dependencies exist")
			} else {
				require.NotContains(t, html, " disabled", "delete button should be enabled when no resource dependencies exist")
			}
		})
	}
}
