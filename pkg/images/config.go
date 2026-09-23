package images

import (
	"go.rtnl.ai/confire"
	"go.rtnl.ai/endeavor/pkg/enum"
)

type ThumbnailConfig struct {
	Width               int                      `split_words:"true" default:"100" desc:"the width of the thumbnail"`
	Height              int                      `split_words:"true" default:"100" desc:"the height of the thumbnail"`
	InterpolationFilter enum.InterpolationFilter `split_words:"true" default:"nearest_neighbor" desc:"the interpolation filter to use for the thumbnail"`
}

func (c *ThumbnailConfig) Validate() (err error) {
	if c.Width <= 0 {
		err = confire.Join(err, confire.Required("thumbnail", "width"))
	}
	if c.Height <= 0 {
		err = confire.Join(err, confire.Required("thumbnail", "height"))
	}
	if c.InterpolationFilter == enum.InterpolationFilterUnknown {
		err = confire.Join(err, confire.Required("thumbnail", "interpolationFilter"))
	}
	return err
}

type Config struct {
	Thumbnail ThumbnailConfig `split_words:"true"`
}
