package components_test

import (
	"bytes"
	"html/template"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/web"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/ulid"
)

func TestMediaPreviews(t *testing.T) {
	conftest.InstallConfig(t, "")
	tmpl, err := template.New("media").Funcs(new(web.Render).FuncMap()).ParseFS(web.Templates(),
		"studio/components/media_preview.html",
		"studio/generations/components/attachment_*.html",
		"studio/experiments/components/modalities.html",
		"studio/testcases/components/alert_message.html",
		"studio/testcases/components/media_tile.html",
		"studio/testcases/forms/text_test_case.html",
		"studio/testcases/partials/media_list.html",
		"studio/testcases/versions/edit.html",
		"studio/testcases/versions/single.html")
	require.NoError(t, err, "shared previews and their callers must parse")
	render := func(t *testing.T, name string, data any) string {
		t.Helper()
		var output bytes.Buffer
		require.NoError(t, tmpl.ExecuteTemplate(&output, name, data), "template %s must render", name)
		return output.String()
	}

	image := &api.Media{DTO: api.DTO{ID: ulid.Make()}, Name: "Landscape in the mountains", ContentType: "image/png", Modality: modality.Image, DownloadURL: "/download/landscape"}
	file := &api.Media{DTO: api.DTO{ID: ulid.Make()}, Name: "Report", ContentType: "application/pdf", Modality: modality.Document, DownloadURL: "/download/report"}
	audio := &api.Media{DTO: api.DTO{ID: ulid.Make()}, Name: "Voice", ContentType: "audio/mpeg", Modality: modality.Audio, DownloadURL: "/download/voice"}
	text := &api.Media{DTO: api.DTO{ID: ulid.Make()}, Name: "Notes", ContentType: "text/plain", Modality: modality.Text, DownloadURL: "/download/notes"}
	media := []*api.Media{image, file, audio, text}
	for _, item := range media {
		t.Run(item.Name, func(t *testing.T) {
			html := render(t, "attachment-item", item)
			require.Contains(t, html, `href="`+item.DownloadURL+`"`, "generation must use the stored download URL")
			require.Contains(t, html, " download ", "generation must retain the download control")
			require.Contains(t, html, item.Name, "generation must display the stored name")
			if item.Modality.IsImage() {
				require.Contains(t, html, `hx-get="/v2/media/`+item.ID.String()+`/thumbnail/ui"`, "images use the thumbnail endpoint")
				require.Contains(t, html, `hx-trigger="intersect once"`, "thumbnail requests must be lazy")
				require.Contains(t, html, "placeholder-glow", "the image must reserve space while loading")
				require.Contains(t, html, "data-media-preview", "image must open the gallery")
			} else {
				require.Contains(t, html, item.ContentType.Icon(), "files keep their MIME icon")
				require.NotContains(t, html, "data-media-preview", "files must not open the gallery")
			}
		})
	}
	for name, data := range map[string]scene.Scene{
		"missing media list": {},
		"empty media list":   scene.Scene{}.WithAPIData(&api.MediaList{}),
	} {
		t.Run(name, func(t *testing.T) {
			html := render(t, "media_list.html", data)
			require.Empty(t, strings.TrimSpace(html), "the picker should omit the list when no media is available")
		})
	}
	t.Run("create form", func(t *testing.T) {
		html := render(t, "textForm", scene.Scene{})
		require.Contains(t, html, `hx-disabled-elt="#addTestCaseBtn"`, "submitting the form should disable the add button")
		require.Contains(t, html, `id="mediaList" hx-disinherit="hx-disabled-elt"`, "thumbnail requests must leave the add button enabled")
	})
	t.Run("picker", func(t *testing.T) {
		data := scene.Scene{}.WithAPIData(&api.MediaList{Media: media})
		data["SelectedMedia"] = map[string]bool{file.ID.String(): true}
		html := render(t, "media_list.html", data)
		require.NotContains(t, html, file.Name, "existing attachments must not appear twice")
		require.Contains(t, html, `title="`+image.Name+`"`, "tooltip must preserve the entire stored name")
		require.Contains(t, html, "Landscape in the mou...", "picker must shorten long names")
		require.Contains(t, html, "image/png", "renamed images still show their MIME type")
		require.Contains(t, html, `hx-swap="innerHTML"`, "thumbnails must override the form's inherited no-swap behavior")
		require.Contains(t, html, `hx-on::before-swap=`, "stale media must be handled before HTMX dispatches responseError")
		require.Contains(t, html, "500", "a missing image blob returns HTTP 500")
		require.Contains(t, html, "event.preventDefault()", "thumbnail errors must prevent the global redirect")
		require.Contains(t, html, "Thumbnail unavailable", "stale media must have an accessible fallback")
		require.Contains(t, html, "data-media-preview", "picker images must open the same gallery as generation images")
		require.Contains(t, html, `name="attachments[]" value="`+image.ID.String()+`"`, "selection submits the media ID")
		require.Contains(t, html, "form-check-input", "checkbox must be visible")
		require.NotContains(t, html, " checked", "available media begins unchecked")
		require.NotContains(t, html, " download ", "picker must not expose generation controls")
		require.Less(t, strings.Index(html, "</a>"), strings.Index(html, "<label"), "preview must be outside the selection label")
	})
	t.Run("existing", func(t *testing.T) {
		html := render(t, "edit.html", map[string]any{"TestCaseVersionDetail": &api.TestCaseVersion{Attachments: media}})
		require.Equal(t, len(media), strings.Count(html, " checked"), "each existing attachment starts selected")
		for _, item := range media {
			require.Contains(t, html, string(item.ContentType), "existing files show their MIME type")
		}
		require.NotContains(t, html, "fa-trash", "existing attachments use checkboxes for removal")
	})
	for _, tc := range []struct {
		name  string
		count int
	}{{"text only", 0}, {"single", 1}, {"multiple", 4}} {
		t.Run(tc.name, func(t *testing.T) {
			version := &api.TestCaseVersion{ContextType: "text/plain", Context: api.NestedJSON(`{"context":"` + strings.Repeat("Describe ", 20) + `"}`), Attachments: media[:tc.count]}
			html := render(t, "single.html", map[string]any{"TestCaseVersionDetail": version})
			require.Contains(t, html, "Describe", "the input context must remain visible")
			require.NotContains(t, html, "data-media-preview", "table must not launch the lightbox")
			require.Equal(t, tc.count > 1, strings.Contains(html, "data-media-more"), "only multiple attachments need a popover")
			if tc.count == 0 {
				require.Contains(t, html, "Show more", "text-only rows retain expansion")
				require.NotContains(t, html, "media-summary", "text-only rows need no attachment space")
				return
			}
			require.Contains(t, html, "media-context-preview", "attachment rows clamp the context")
			require.Contains(t, html, image.ContentType.Icon(), "summary identifies the first file type")
			require.Contains(t, html, `title="`+image.Name+`"`, "summary tooltip must include the complete name")
			require.Contains(t, html, "image/png", "summary includes the first MIME type")
			if tc.count > 1 {
				require.Contains(t, html, "+3 more", "count excludes the first attachment")
				for _, item := range media[1:] {
					require.Contains(t, html, item.Name+" · "+string(item.ContentType), "popover includes remaining file details")
				}
			}
		})
	}
}
