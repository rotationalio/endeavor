package components_test

import (
	"bytes"
	"html/template"
	"testing"

	"github.com/stretchr/testify/require"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/web"
	"go.rtnl.ai/horizon/modality"
	"go.rtnl.ai/ulid"
)

func TestMediaPreview(t *testing.T) {
	conftest.InstallConfig(t, "")
	tmpl, err := template.New("preview").Funcs(new(web.Render).FuncMap()).ParseFS(web.Templates(), "components/media_preview.html")
	require.NoError(t, err, "the shared media preview must parse")

	t.Run("image", func(t *testing.T) {
		image := &api.Media{DTO: api.DTO{ID: ulid.Make()}, Modality: modality.Image, DownloadURL: "/download/photo.png"}
		var out bytes.Buffer
		require.NoError(t, tmpl.ExecuteTemplate(&out, "media-preview", image), "the image preview must render")
		require.Contains(t, out.String(), `hx-get="/v2/media/`+image.ID.String()+`/thumbnail/ui"`, "the thumbnail must use the image ID")
		require.Contains(t, out.String(), `href="`+image.DownloadURL+`"`, "the preview must link to the full image")
		require.Contains(t, out.String(), "data-media-preview", "the image must trigger the lightbox")
	})

	t.Run("document", func(t *testing.T) {
		file := &api.Media{Modality: modality.Document, ContentType: "application/pdf"}
		var out bytes.Buffer
		require.NoError(t, tmpl.ExecuteTemplate(&out, "media-preview", file), "the document preview must render")
		require.Contains(t, out.String(), file.ContentType.Icon(), "the document must display its MIME icon")
		require.NotContains(t, out.String(), "data-media-preview", "the document must not trigger the lightbox")
	})
}
