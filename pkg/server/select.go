package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

const (
	mimeTypeOptionsTemplate = "studio/experiments/components/mimetypes.html"
)

// Returns the static mimetype select options.
//
// NOTE: the handler func is initialized when the route is created and that is when the
// HTMX template is rendered. The rendered template is essentially cached into memory
// and returned as fast as possible.
//
// NOTE: if the template is incorrect then this method will panic when routes are created.
func (s *Server) SelectMimeType() HandlerFunc {
	cached := s.CacheTemplate(
		mimeTypeOptionsTemplate,
		scene.New(nil).WithAPIData(media.MimeTypeOptions()),
	)

	return func(ctx context.Context, c *gin.Context) *errors.HTTPError {
		// Write the cached template into the response body.
		c.DataFromReader(http.StatusOK, cached.ContentLength(), cached.ContentType(), cached.Reader(), nil)
		return nil
	}
}
