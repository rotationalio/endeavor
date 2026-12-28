package testcases_test

import (
	"bytes"
	"html/template"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/web"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/ulid"
)

func TestMediaTile(t *testing.T) {
	conftest.InstallConfig(t, "")
	tmpl, err := template.New("picker").Funcs(new(web.Render).FuncMap()).ParseFS(web.Templates(),
		"components/media_preview.html",
		"studio/experiments/components/modalities.html",
		"studio/testcases/components/alert_message.html",
		"studio/testcases/components/media_tile.html",
		"studio/testcases/forms/text_test_case.html",
		"studio/testcases/partials/media_list.html",
		"studio/testcases/versions/edit.html",
	)
	require.NoError(t, err, "the test case media picker and forms must parse")
	existing := &api.Media{DTO: api.DTO{ID: ulid.Make()}, Modality: modality.Document, ContentType: "application/pdf"}
	available := &api.Media{DTO: api.DTO{ID: ulid.Make()}, Modality: modality.Image, ContentType: "image/png"}

	t.Run("available attachments", func(t *testing.T) {
		data := scene.Scene{}.WithAPIData(&api.MediaList{Media: []*api.Media{existing, available}})
		data["SelectedMedia"] = map[string]bool{existing.ID.String(): true}
		var out bytes.Buffer
		require.NoError(t, tmpl.ExecuteTemplate(&out, "media_list.html", data), "the media picker must render")
		require.NotContains(t, out.String(), existing.ID.String(), "the picker must exclude existing attachments")
		require.Contains(t, out.String(), `value="`+available.ID.String()+`"`, "unselected media must remain available")
	})

	t.Run("existing attachments", func(t *testing.T) {
		version := &api.TestCaseVersion{Attachments: []*api.Media{existing}}
		var out bytes.Buffer
		require.NoError(t, tmpl.ExecuteTemplate(&out, "edit.html", map[string]any{"TestCaseVersionDetail": version}), "the edit form must render")
		require.Regexp(t, `<input type="checkbox" name="attachments\[\]" value="`+existing.ID.String()+`"[^>]*\schecked\b`, out.String(), "the checked attachment must submit its media ID")
	})

	t.Run("thumbnail requests", func(t *testing.T) {
		var out bytes.Buffer
		require.NoError(t, tmpl.ExecuteTemplate(&out, "textForm", scene.Scene{}), "the create form must render")
		require.Contains(t, out.String(), `hx-disabled-elt="#addTestCaseBtn"`, "form submission must disable the add button")
		require.Contains(t, out.String(), `id="mediaList" hx-disinherit="hx-disabled-elt"`, "thumbnail requests must leave the add button enabled")
	})
}
