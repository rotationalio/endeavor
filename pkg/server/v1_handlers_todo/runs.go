//go:build legacy_v1

// FIXME: (v2-store) retained v1 runs handlers for future v2 parity.

package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListRuns(c *gin.Context) {
	var (
		err    error
		in     *api.RunListQuery
		taskID ulid.ULID
		cursor *models.ULIDCursor
		page   *models.RunPage
		out    *api.RunList
	)
	ctx, span, spanEnd := newSpan(c, "api.listRuns")
	defer func() { spanEnd("listed runs", err) }()

	// Parse the task ID from the URL parameters
	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Task, taskID))

	// Parse the URL parameters from the input request
	in = &api.RunListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse run list query"))
		return
	}

	// Get the cursor for pagination requests
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the list of runs from the store
	if page, err = s.store.ListRuns(ctx, taskID, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list runs"))
		return
	}

	// Convert the run page to an API response
	if out, err = api.NewRunList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process run list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{gin.MIMEJSON, gin.MIMEHTML},
		Data:     out,
		HTMLName: "partials/runs/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) RetrieveRun(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
		run *models.Run
		out *api.Run
	)
	ctx, span, spanEnd := newSpan(c, "api.retrieveRun")
	defer func() { spanEnd("retrieved run", err) }()

	// Parse the run ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("run not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Run, id))

	// Fetch the run from the store
	if run, err = s.store.RetrieveRun(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("run not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve run"))
		return
	}

	// Convert the run to an API response
	if out, err = api.NewRun(run); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process run request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{gin.MIMEJSON, gin.MIMEHTML},
		Data:     out,
		HTMLName: "partials/runs/detail.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
}

func (s *Server) DeleteRun(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)
	ctx, span, spanEnd := newSpan(c, "api.deleteRun")
	defer func() { spanEnd("deleted run", err) }()

	// Parse the run ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("run not found"))
		return
	}
	span.SetAttributes(attrs.ULID(resource.Run, id))

	// Delete the run from the store
	if err = s.store.DeleteRun(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("run not found"))
			return
		}

		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete run"))
		return
	}

	// If this is an HTMX request, trigger the run delete event
	if htmx.TriggerDeleteEvent(c, htmx.HTMXRun) {
		return
	}

	c.JSON(http.StatusNoContent, api.Reply{Success: true})
}
