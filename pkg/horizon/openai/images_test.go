package openai_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/openai"
)

func TestParseImageList(t *testing.T) {
	t.Run("ChatCompletionsImages", func(t *testing.T) {
		raw := []byte(`[
			{
				"type": "image_url",
				"image_url": {
					"url": "data:image/png;base64,iVBORw0KGgo="
				}
			},
			{
				"type": "image_url",
				"image_url": {
					"url": "data:image/jpeg;base64,/9j/4AAQ"
				}
			}
		]`)

		out, err := openai.ParseImageList(raw)
		require.NoError(t, err)
		require.Len(t, out, 2)
		require.Equal(t, media.ImagePNG, out[0].MimeType)
		require.Equal(t, "image-0.png", out[0].Filename)
		require.Equal(t, "data:image/png;base64,iVBORw0KGgo=", out[0].URL)
		require.Equal(t, media.ImageJPEG, out[1].MimeType)
		require.Equal(t, "image-1.jpg", out[1].Filename)
	})

	t.Run("ImagesAPIData", func(t *testing.T) {
		raw := []byte(`[
			{"b64_json": "iVBORw0KGgo=", "media_type": "image/png"},
			{"b64_json": "PHN2Zz4=", "media_type": "image/svg+xml"}
		]`)

		out, err := openai.ParseImageList(raw)
		require.NoError(t, err)
		require.Len(t, out, 2)
		require.Equal(t, media.ImagePNG, out[0].MimeType)
		require.Equal(t, "data:image/png;base64,iVBORw0KGgo=", out[0].URL)
		require.Equal(t, media.ImageSVG, out[1].MimeType)
		require.Equal(t, "image-1.svg", out[1].Filename)
		require.Equal(t, "data:image/svg+xml;base64,PHN2Zz4=", out[1].URL)
	})

	t.Run("Empty", func(t *testing.T) {
		out, err := openai.ParseImageList(nil)
		require.NoError(t, err)
		require.Empty(t, out)

		out, err = openai.ParseImageList([]byte("null"))
		require.NoError(t, err)
		require.Empty(t, out)
	})

	t.Run("InvalidJSON", func(t *testing.T) {
		_, err := openai.ParseImageList([]byte(`{"b64_json":"x"}`))
		require.Error(t, err)
	})
}
