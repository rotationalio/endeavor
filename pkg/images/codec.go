package images

import (
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"

	"go.rtnl.ai/x/mime"
	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
)

func NewCodec(imageType mime.Type) (Codec, error) {
	// TODO: Add codec options (e.g. quality for JPEG)
	switch imageType {
	case mime.ImageJPEG:
		return &JPEGCodec{}, nil
	case mime.ImagePNG:
		return &PNGCodec{}, nil
	case mime.ImageGIF:
		return &GIFCodec{}, nil
	case mime.ImageTIFF:
		return &TIFFCodec{}, nil
	case mime.ImageBMP:
		return &BMPCodec{}, nil
	default:
		return nil, ErrUnsupportedFormat
	}
}

// The Codec interface is used to encode and decode images.
type Codec interface {
	Encode(w io.Writer, m image.Image) error
	Decode(r io.Reader) (image.Image, error)
}

type JPEGCodec struct {
	options *jpeg.Options
}

func (c *JPEGCodec) Encode(w io.Writer, m image.Image) error {
	return jpeg.Encode(w, m, c.options)
}

func (c *JPEGCodec) Decode(r io.Reader) (image.Image, error) {
	return jpeg.Decode(r)
}

type PNGCodec struct{}

func (c *PNGCodec) Encode(w io.Writer, m image.Image) error {
	return png.Encode(w, m)
}

func (c *PNGCodec) Decode(r io.Reader) (image.Image, error) {
	return png.Decode(r)
}

type GIFCodec struct {
	options *gif.Options
}

func (c *GIFCodec) Encode(w io.Writer, m image.Image) error {
	return gif.Encode(w, m, c.options)
}

func (c *GIFCodec) Decode(r io.Reader) (image.Image, error) {
	return gif.Decode(r)
}

type TIFFCodec struct {
	options *tiff.Options
}

func (c *TIFFCodec) Encode(w io.Writer, m image.Image) error {
	return tiff.Encode(w, m, c.options)
}

func (c *TIFFCodec) Decode(r io.Reader) (image.Image, error) {
	return tiff.Decode(r)
}

type BMPCodec struct{}

func (c *BMPCodec) Encode(w io.Writer, m image.Image) error {
	return bmp.Encode(w, m)
}

func (c *BMPCodec) Decode(r io.Reader) (image.Image, error) {
	return bmp.Decode(r)
}
