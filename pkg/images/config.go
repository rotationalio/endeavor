package images

import "go.rtnl.ai/confire"

type ThumbnailConfig struct {
	Width  int `split_words:"true" default:"100" desc:"the width of the thumbnail"`
	Height int `split_words:"true" default:"100" desc:"the height of the thumbnail"`
}

func (c *ThumbnailConfig) Validate() (err error) {
	if c.Width <= 0 {
		err = confire.Join(err, confire.Required("thumbnail", "width"))
	}
	if c.Height <= 0 {
		err = confire.Join(err, confire.Required("thumbnail", "height"))
	}
	return err
}

type Config struct {
	Thumbnail ThumbnailConfig `split_words:"true"`
}
