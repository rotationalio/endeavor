package server

import (
	"context"
	"net/http"
	"sync/atomic"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

func Poll(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.forgotPasswordPage")
	defer func() { spanEnd("rendered forgot password page", nil) }()

	c.HTML(http.StatusOK, "admin/poll/index.html", scene.New(c))
}

func HTMXPoll() HandlerFunc {
	var count atomic.Uint64
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		// Stop polling after 4 requests.
		if val := count.Add(1); val%4 == 0 {
			// Return an HTMX 286 response to stop the front-end from polling.
			c.Status(htmx.CancelPolling)
		} else {
			// Render the HTMX partial response.
			out := scene.New(c)
			out["Count"] = val
			c.HTML(http.StatusOK, "admin/poll/partials/htmx.html", out)
		}

		return nil
	}
}

func HTMXLoadPoll() HandlerFunc {
	var count atomic.Uint64
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		// Render the HTMX partial response.
		val := count.Add(1)
		out := scene.New(c)
		out["Count"] = val
		c.HTML(http.StatusOK, "admin/poll/partials/load.html", out)
		return nil
	}
}
