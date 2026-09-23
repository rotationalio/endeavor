package images

import "errors"

var (
	ErrUnsupportedFormat = errors.New("unsupported image format")
	ErrUnsupportedFilter = errors.New("unsupported interpolation filter")
)
