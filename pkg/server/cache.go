package server

import (
	"fmt"

	"github.com/gin-gonic/gin/render"
	"go.rtnl.ai/endeavor/pkg/web"
)

// Renders a template into a cached response to prevent any allocations during static
// responses that don't change except for when Endeavor starts up.
func (s *Server) CacheTemplate(name string, data interface{}) *web.CachedResponse {
	renderer := s.router.HTMLRender.Instance(name, data)
	cached := &web.CachedResponse{}
	if err := renderer.Render(cached); err != nil {
		panic(fmt.Errorf("could not render template: %w", err))
	}
	return cached
}

// Renders a JSON object into a cached response to prevent any allocations during static
// responses that don't change except for when Endeavor starts up.
func (s *Server) CacheJSON(data interface{}) *web.CachedResponse {
	renderer := render.JSON{Data: data}
	cached := &web.CachedResponse{}
	if err := renderer.Render(cached); err != nil {
		panic(fmt.Errorf("could not render JSON: %w", err))
	}
	return cached
}
