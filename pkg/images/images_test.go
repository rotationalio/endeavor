package images_test

import (
	"bytes"
	"os"
	"testing"

	"github.com/disintegration/imaging"
	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/images"
)

func TestDefaultThumbnail(t *testing.T) {
	// Test creating a default thumbnail
	f, err := os.Open("testdata/logo.png")
	require.NoError(t, err)
	defer f.Close()

	data, err := images.DefaultThumbnail(f, media.ImagePNG)
	require.NoError(t, err)
	require.NotNil(t, data)

	// Check the thumbnail is the correct size
	img, err := imaging.Decode(bytes.NewReader(data))
	require.NoError(t, err)
	require.Equal(t, 100, img.Bounds().Dx())
	require.Equal(t, 100, img.Bounds().Dy())
}

func TestUnsupportedFormat(t *testing.T) {
	f, err := os.Open("testdata/logo.png")
	require.NoError(t, err)
	defer f.Close()

	_, err = images.DefaultThumbnail(f, media.ImageIcon)
	require.ErrorIs(t, err, images.ErrUnsupportedFormat)
}
