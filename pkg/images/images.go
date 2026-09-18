package images

import (
	"bytes"
	"image"
	"io"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"golang.org/x/image/draw"
)

const (
	defaultThumbnailWidth  = 100
	defaultThumbnailHeight = 100
	defaultThumbnailFilter = enum.InterpolationFilterNearestNeighbor
)

func DefaultThumbnail(f io.Reader, imageType media.Type) (data []byte, err error) {
	return Thumbnail(f, imageType, defaultThumbnailWidth, defaultThumbnailHeight, defaultThumbnailFilter)
}

func Thumbnail(f io.Reader, imageType media.Type, width int, height int, filter enum.InterpolationFilter) (data []byte, err error) {
	var codec Codec
	if codec, err = NewCodec(imageType); err != nil {
		return nil, err
	}

	var src image.Image
	if src, err = codec.Decode(f); err != nil {
		return nil, err
	}

	var interpolator draw.Interpolator
	if interpolator, err = interpolationFilter(filter); err != nil {
		return nil, err
	}

	// Create the thumbnail with the target dimensions
	dst := image.NewRGBA(image.Rect(0, 0, width, height))
	interpolator.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)

	var writer bytes.Buffer
	if err = codec.Encode(&writer, dst); err != nil {
		return nil, err
	}

	return writer.Bytes(), nil
}

type EncoderDecoder interface {
	Encode(w io.Writer, m image.Image) error
	Decode(r io.Reader) (image.Image, error)
}

func interpolationFilter(filter enum.InterpolationFilter) (draw.Interpolator, error) {
	switch filter {
	case enum.InterpolationFilterNearestNeighbor:
		return draw.NearestNeighbor, nil
	case enum.InterpolationFilterBiLinear:
		return draw.BiLinear, nil
	case enum.InterpolationFilterApproxBiLinear:
		return draw.ApproxBiLinear, nil
	case enum.InterpolationFilterCatmullRom:
		return draw.CatmullRom, nil
	default:
		return nil, ErrUnsupportedFilter
	}
}
