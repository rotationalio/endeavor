package scene

import "go.rtnl.ai/endeavor/pkg/api/v2"

func (s Scene) MediaList() *api.MediaList {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.MediaList); ok {
			return out
		}
	}
	return nil
}

func (s Scene) MediaDetail() *api.Media {
	if data, ok := s[APIData]; ok {
		if out, ok := data.(*api.Media); ok {
			return out
		}
	}
	return nil
}
