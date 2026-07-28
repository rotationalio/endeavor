package server

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/evaluation"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

func (s *Server) ListMetrics(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err     error
		in      *api.MetricListQuery
		taskID  any
		metrics []*models.Metric
		out     *api.MetricsList
	)

	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	in = &api.MetricListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse metric list query")
	}

	if metrics, err = s.store.ListMetricsForTask(ctx, taskID, in.Filter(DefaultListOrder)); err != nil {
		return s.ReplyStoreError(err, resource.Metric)
	}

	out = api.NewMetricsList(metrics, &in.PageQuery)
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/metrics/partials/list.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})

	return nil
}

func (s *Server) CreateMetric(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err    error
		taskID any
		in     *api.Metric
		metric *models.Metric
	)

	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	in = &api.Metric{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse metric data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate metric data")
	}

	if metric, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process metric data")
	}

	metric.SetTaskIdentifier(taskID)
	if err = s.store.CreateMetric(ctx, metric); err != nil {
		return s.ReplyStoreError(err, resource.Metric)
	}

	// If this is an HTMX request, trigger the metric created event.
	if htmx.TriggerCreateEvent(c, htmx.HTMXMetric) {
		return
	}

	c.JSON(http.StatusCreated, api.NewMetric(metric))
	return nil
}

const (
	metricDetailTemplate = "partials/metrics/detail.html"
	metricEditTemplate   = "studio/metrics/forms/edit.html"
	metricDeleteTemplate = "components/modals/delete.html"
)

func (s *Server) RetrieveMetric(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err    error
			id     any
			metric *models.Metric
		)

		if id, herr = ParseIdentifier(c, "id"); herr != nil {
			return herr
		}

		if metric, err = s.store.RetrieveMetric(ctx, id); err != nil {
			return s.ReplyStoreError(err, resource.Metric)
		}

		out := api.NewMetric(metric)
		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithResource(resource.Metric, out.Name, out.URL(metric.TaskID, true)).WithAPIData(out),
		})

		return nil
	}
}

func (s *Server) UpdateMetric(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err            error
		id             any
		in             *api.Metric
		metric         *models.Metric
		existingMetric *models.Metric
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	in = &api.Metric{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse metric data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate metric data")
	}

	if existingMetric, err = s.store.RetrieveMetric(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Metric)
	}

	if metric, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process metric data")
	}

	// Preserve the task association when updating the metric. The update form
	// only contains editable metric fields and does not submit task_id.
	metric.TaskID = existingMetric.TaskID
	metric.SetIdentifier(id)
	if err = s.store.UpdateMetric(ctx, metric); err != nil {
		return s.ReplyStoreError(err, resource.Metric)
	}
	// If this is an HTMX request, trigger the metric updated event.
	if htmx.TriggerUpdateEvent(c, htmx.HTMXMetric) {
		return
	}

	c.JSON(http.StatusOK, api.NewMetric(metric))
	return nil
}

func (s *Server) DeleteMetric(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err error
		id  any
	)

	if id, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	if err = s.store.DeleteMetric(ctx, id); err != nil {
		return s.ReplyStoreError(err, resource.Metric)
	}

	// If this is an HTMX request, trigger the metric deleted event.
	if htmx.TriggerDeleteEvent(c, htmx.HTMXMetric) {
		return
	}

	c.Status(http.StatusNoContent)
	return nil
}

// Returns a list of all system metrics available to be added to a task (e.g. all
// system metrics that are not already added to the task).
func (s *Server) AvailableSystemMetrics(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err          error
		in           *api.MetricListQuery
		taskID       any
		alreadyAdded []int16
		out          *api.MetricsList
	)

	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	in = &api.MetricListQuery{}
	if err = c.BindQuery(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse metric list query")
	}

	if alreadyAdded, err = s.store.ListSystemMetricsForTask(ctx, taskID, in.Filter(DefaultListOrder)); err != nil {
		return s.ReplyStoreError(err, resource.Metric)
	}

	out = api.NewMetricsList(evaluation.SystemMetrics(alreadyAdded...), &in.PageQuery)
	c.Negotiate(http.StatusOK, gin.Negotiate{
		Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
		Data:     out,
		HTMLName: "studio/metrics/partials/system.html",
		HTMLData: scene.New(c).WithAPIData(out),
	})
	return nil
}

// Add a system metric to a task. System metrics can only be added to a task via this
// method to ensure they're computed correctly. However, once added, they can be edited
// and deleted like any other metric.
func (s *Server) AddSystemMetric(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err    error
		taskID any
		in     *api.SystemMetric
		metric *models.Metric
	)

	if taskID, herr = ParseIdentifier(c, "id"); herr != nil {
		return herr
	}

	in = &api.SystemMetric{}
	if err = c.BindJSON(in); err != nil {
		return api.Error(http.StatusBadRequest, err, "could not parse metric data")
	}

	if err = in.Validate(c.Request.Method); err != nil {
		return api.Error(http.StatusUnprocessableEntity, err, "could not validate metric data")
	}

	if metric, err = in.Model(); err != nil {
		return api.Error(http.StatusInternalServerError, err, "could not process metric data")
	}

	metric.SetTaskIdentifier(taskID)
	if err = s.store.CreateMetric(ctx, metric); err != nil {
		return s.ReplyStoreError(err, resource.Metric)
	}

	// If this is an HTMX request, trigger the metric created event.
	if htmx.TriggerCreateEvent(c, htmx.HTMXMetric) {
		return
	}

	c.JSON(http.StatusCreated, api.NewMetric(metric))
	return nil
}
