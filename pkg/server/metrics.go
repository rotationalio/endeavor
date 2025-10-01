package server

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	dberr "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/ulid"
)

func (s *Server) ListMetrics(c *gin.Context) {
	var (
		err    error
		id     ulid.ULID
		in     *api.MetricListQuery
		out    *api.MetricList
		page   *models.MetricPage
		cursor *models.ULIDCursor
	)

	// Parse the task ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("invalid task ID"))
		return
	}

	// Parse the list query from the request
	in = &api.MetricListQuery{}
	if err = c.BindQuery(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse metric list query"))
		return
	}

	// Create the cursor from the request
	if cursor, err = in.Cursor(); err != nil {
		c.JSON(http.StatusUnprocessableEntity, api.Error(err))
		return
	}

	// Fetch the metrics from the store
	if page, err = s.store.ListMetrics(c.Request.Context(), id, cursor); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not list metrics"))
		return
	}

	// Convert the metrics page to an API response
	if out, err = api.NewMetricList(page); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not process metric list request"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/metrics/list.html",
	})
}

func (s *Server) GetMetric(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
		out *models.Metric
	)

	// Parse the metric ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("invalid metric ID"))
		return
	}

	// Fetch the metric from the store
	if out, err = s.store.RetrieveMetric(c.Request.Context(), id); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve metric"))
		return
	}

	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "partials/metrics/detail.html",
	})
}

func (s *Server) CreateMetric(c *gin.Context) {
	var (
		err    error
		in     *api.Metric
		taskID ulid.ULID
		metric *models.Metric
	)

	// Parse the task ID from the URL parameters
	if taskID, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusNotFound, api.Error("task not found"))
		return
	}

	// Bind the request body to the metric input
	in = &api.Metric{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse metric data"))
		return
	}

	// Validate the input
	if err = in.Validate(true); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("invalid metric data"))
		return
	}

	// Create the metric in the store
	if metric, err = in.Model(); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not convert metric data"))
		return
	}
	metric.TaskID = taskID

	if err = s.store.CreateMetric(c.Request.Context(), metric); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not create metric"))
		return
	}

	// If this is an HTMX request, trigger the metric created event.
	if htmx.TriggerCreateEvent(c, htmx.HTMXMetric) {
		return
	}

	c.JSON(http.StatusCreated, api.NewMetric(metric))
}

func (s *Server) UpdateMetric(c *gin.Context) {
	var (
		err    error
		id     ulid.ULID
		in     *api.Metric
		metric *models.Metric
	)

	// Parse the metric ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusNotFound, api.Error("metric not found"))
		return
	}

	// Bind the request body to the metric input
	in = &api.Metric{}
	if err = c.BindJSON(in); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("could not parse metric data"))
		return
	}

	// Validate the input
	if err = in.Validate(false); err != nil {
		c.Error(err)
		c.JSON(http.StatusBadRequest, api.Error("invalid metric data"))
		return
	}

	// Fetch the existing metric from the store
	if metric, err = s.store.RetrieveMetric(c.Request.Context(), id); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not retrieve metric"))
		return
	}

	if err = s.store.UpdateMetric(c.Request.Context(), metric); err != nil {
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not update metric"))
		return
	}

	// If this is an HTMX request, trigger the metric updated event.
	if htmx.TriggerUpdateEvent(c, htmx.HTMXMetric) {
		return
	}

	c.JSON(http.StatusOK, api.NewMetric(metric))
}

func (s *Server) DeleteMetric(c *gin.Context) {
	var (
		err error
		id  ulid.ULID
	)

	// Parse the metric ID from the URL parameters
	if id, err = ulid.Parse(c.Param("id")); err != nil {
		c.Error(err)
		c.JSON(http.StatusNotFound, api.Error("metric not found"))
		return
	}

	// Delete the metric from the store
	if err = s.store.DeleteMetric(c.Request.Context(), id); err != nil {
		if errors.Is(err, dberr.ErrNotFound) {
			c.JSON(http.StatusNotFound, api.Error("metric not found"))
			return
		}
		c.Error(err)
		c.JSON(http.StatusInternalServerError, api.Error("could not delete metric"))
		return
	}

	c.JSON(http.StatusNoContent, nil)
}
