package images

import (
	"bytes"
	"image"
	"io"

	"github.com/disintegration/imaging"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
)

const (
	defaultThumbnailWidth  = 100
	defaultThumbnailHeight = 100
)

func DefaultThumbnail(f io.Reader, imageType media.Type) (data []byte, err error) {
	return Thumbnail(f, imageType, defaultThumbnailWidth, defaultThumbnailHeight, imaging.Lanczos)
}

func Thumbnail(f io.Reader, imageType media.Type, width int, height int, filter imaging.ResampleFilter) (data []byte, err error) {
	var src image.Image
	if src, _, err = image.Decode(f); err != nil {
		return nil, err
	}

	var format imaging.Format
	if format, err = imageFormat(imageType); err != nil {
		return nil, err
	}

	var writer bytes.Buffer
	thumb := imaging.Thumbnail(src, width, height, filter)
	if err = imaging.Encode(&writer, thumb, format); err != nil {
		return nil, err
	}

	return writer.Bytes(), nil
}

func imageFormat(format media.Type) (imaging.Format, error) {
	switch format {
	case media.ImageJPEG:
		return imaging.JPEG, nil
	case media.ImagePNG:
		return imaging.PNG, nil
	case media.ImageGIF:
		return imaging.GIF, nil
	case media.ImageTIFF:
		return imaging.TIFF, nil
	case media.ImageBMP:
		return imaging.BMP, nil
	default:
		return 0, ErrUnsupportedFormat
	}
}
