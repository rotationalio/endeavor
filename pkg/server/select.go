package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/x/mime"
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
		scene.New(nil).WithAPIData(
			MimeTypeOptions(),
		),
	)

	return func(ctx context.Context, c *gin.Context) *errors.HTTPError {
		// Write the cached template into the response body.
		c.DataFromReader(http.StatusOK, cached.ContentLength(), cached.ContentType(), cached.Reader(), nil)
		return nil
	}
}

// Returns a list of media types that are allowed as options to be selected in a form.
// This is not the entire list of media types, but rather the subset that are allowed
// to be used in inference via Endeavor's API. If new options are required then they
// should be added to the list of allowed media types.
//
// NOTE: This list is cached and rendered as a static HTMX template for the front-end.
func MimeTypeOptions() []mime.Type {
	return []mime.Type{
		/*ApplicationAll,
		 AudioAll,
		FontAll,
		ImageAll, */
		/* TextAll, */
		/* VideoAll, */
		/* ApplicationCalendarJSON,
		ApplicationGeoJSON, */
		mime.ApplicationJSON,
		/* ApplicationPDF,
		ApplicationXML,
		ApplicationYAML, */
		/* 		AudioMP4, */
		mime.ImageHEIC,
		mime.ImageJPEG,
		mime.ImagePNG,
		mime.ImageTIFF,
		/* MultipartFormData, */
		/* TextCalendar,
		TextCSV,
		TextHTML, */
		mime.TextMarkdown,
		mime.TextPlain,
		/* 		VideoH264,
		   		VideoMP4,
		   		VideoMPEG, */
	}
}
