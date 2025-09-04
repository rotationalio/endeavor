package slug

import "errors"

var (
	ErrEmptySlug   = errors.New("slug cannot be empty")
	ErrInvalidSlug = errors.New("slug contains invalid characters")
)
