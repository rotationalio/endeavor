package server

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/radish/broker/cursor"
	"go.rtnl.ai/radish/models"
	radish "go.rtnl.ai/radish/models"
)

func (s *Server) RadishDashboardPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.radishDashboardPage")
	defer func() { spanEnd("rendered radish dashboard", nil) }()

	ctx := scene.New(c).ForPage("radish")
	c.HTML(http.StatusOK, "admin/radish/dashboard.html", ctx)
}

func (s *Server) RadishInfo(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		out *radish.QueueStatus
	)

	if out, err = daikon.QueueStatus(ctx); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not get radish queue status")
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "admin/radish/partials/info.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

func (s *Server) RadishTimeSeries(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		in  *api.RadishSeriesQuery
		err error
		out models.Series
	)

	in = &api.RadishSeriesQuery{}
	if err = c.ShouldBindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse radish time series query")
	}

	if out, err = daikon.TimeSeries(ctx, in.After, in.Before, in.Interval); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not get radish time series")
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "admin/radish/partials/series.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

func (s *Server) RadishList(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		out []*models.TaskMeta
	)

	if out, err = daikon.List(ctx, cursor.Where()); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not get radish task list")
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "admin/radish/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

func (s *Server) RadishDetail(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		id  int64
		err error
		out *models.TaskMeta
	)

	if id, err = strconv.ParseInt(c.Param("id"), 10, 64); err != nil {
		return api.Error(http.StatusNotFound, errors.ErrNotFound, "unknown radish task identifier")
	}

	if out, err = daikon.Info(ctx, id); err != nil {
		if errors.Is(err, errors.ErrNotFound) {
			return api.Error(http.StatusNotFound, err, "radish task not found")
		}
		return api.Error(http.StatusInternalServerError, err, "could not get radish task detail")
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "admin/radish/partials/single.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}
