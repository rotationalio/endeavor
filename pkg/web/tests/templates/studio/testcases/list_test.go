package testcases_test

import (
	"bytes"
	"html/template"
	"path"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/web"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func TestVersionToggle(t *testing.T) {
	conftest.InstallConfig(t, "")
	tmpl, err := template.New("cases").Funcs(new(web.Render).FuncMap()).ParseFS(web.Templates(),
		"components/timestamp.html",
		"components/alerts.html",
		"studio/testcases/components/table_buttons.html",
		"studio/testcases/partials/list.html",
	)
	require.NoError(t, err, "the test case list must parse")

	for _, tc := range []struct {
		name    string
		history bool
	}{
		{"only version one", false},
		{"version one with an older version", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			latest := &api.TestCaseVersion{Version: 1, HasOlderVersions: tc.history}
			data := scene.Scene{}.WithAPIData(&api.TestCaseList{TestCases: []*api.TestCase{{Title: "Example", Latest: latest}}})
			var out bytes.Buffer
			require.NoError(t, tmpl.ExecuteTemplate(&out, "list.html", data), "the list must render with version one")
			if tc.history {
				require.Contains(t, out.String(), "View All Versions", "older versions must be accessible")
			} else {
				require.NotContains(t, out.String(), "View All Versions", "a single version has no history to expand")
			}
		})
	}
}

func TestTestCaseVersionLabels(t *testing.T) {
	conftest.InstallConfig(t, "")
	legacy := &api.TestCaseVersion{ID: ulid.Make(), Version: 0}
	latest := &api.TestCaseVersion{ID: ulid.Make(), Version: 1}
	tc := &api.TestCase{Title: "Example", Latest: latest, VersionDetails: []*api.TestCaseVersion{latest, legacy}}
	history := &api.TestCase{Title: tc.Title, VersionDetails: []*api.TestCaseVersion{legacy}}
	list := &api.TestCaseList{TestCases: []*api.TestCase{tc}}

	for _, tt := range []struct {
		path string
		data scene.Scene
		want []string
	}{
		{"partials/list.html", scene.Scene{}.WithAPIData(list), []string{">v1<"}},
		{"versions/list.html", scene.Scene{}.WithAPIData(history), []string{">v0<"}},
		{"partials/select.html", scene.Scene{}.WithAPIData(list), []string{">Version 1<", ">Version 0<"}},
	} {
		t.Run(tt.path, func(t *testing.T) {
			tmpl, err := template.New("cases").Funcs(new(web.Render).FuncMap()).ParseFS(web.Templates(),
				"components/timestamp.html", "components/alerts.html",
				"studio/testcases/components/table_buttons.html", "studio/testcases/"+tt.path)
			require.NoError(t, err, "the version template must parse")
			var out bytes.Buffer
			require.NoError(t, tmpl.ExecuteTemplate(&out, path.Base(tt.path), tt.data), "the version template must render")
			for _, label := range tt.want {
				require.Contains(t, out.String(), label, "version labels should match stored numbers")
			}
		})
	}
}
