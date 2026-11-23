package server

import (
	"context"
	"encoding/json"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal"
)

const (
	operationsMetricsTemplate  = "workspace/dashboard/components/metrics/operations.html"
	usageMetricsTemplate       = "workspace/dashboard/components/metrics/usage.html"
	usageActivityTemplate      = "workspace/dashboard/components/metrics/activity.html"
	performanceMetricsTemplate = "workspace/dashboard/components/metrics/performance.html"
)

func (s *Server) OperationsMetrics(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err     error
			metrics *models.OperationMetrics
			out     *api.OperationsMetrics
		)

		// Retrieve operation metrics
		if metrics, err = s.store.RetrieveOperationMetrics(ctx); err != nil {
			return s.ReplyStoreError(err, resource.OperationMetrics)
		}

		out = api.NewOperationsMetrics(metrics)
		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})

		return nil
	}
}

func (s *Server) UsageMetrics(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err   error
			usage *models.Usage
			in    *api.UsageQuery
			out   *api.UsageMetrics
		)

		in = &api.UsageQuery{}
		if err = c.BindQuery(in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse usage metrics query")
		}

		if err = in.Validate(); err != nil {
			return api.Error(http.StatusUnprocessableEntity, err, "could not validate usage metrics query")
		}

		if s.conf.Fixtures.Enabled {
			var data []byte
			if data, err = os.ReadFile(s.conf.Fixtures.UsageMetrics); err != nil {
				return api.Error(http.StatusInternalServerError, err, "could not read usage metrics fixture")
			}
			out = &api.UsageMetrics{}
			if err = json.Unmarshal(data, out); err != nil {
				return api.Error(http.StatusInternalServerError, err, "could not unmarshal usage metrics fixture")
			}
		} else {
			// Retrieve usage metrics. If the global metrics do not exist, then a
			// zero-value is returned.
			if usage, err = s.store.RetrieveUsage(ctx, config.GlobalUsageMetricsID); err != nil {
				if errors.Is(err, tidal.ErrNotFound) {
					usage = &models.Usage{}
				} else {
					return s.ReplyStoreError(err, resource.UsageMetrics)
				}
			}

			// TODO: Query aggregated usage metrics over the given time period.
			out = &api.UsageMetrics{
				UsageInfo: *api.NewUsageInfo(usage),
			}
		}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})

		return nil
	}
}

func (s *Server) UsageActivity(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err error
			in  *api.UsageMetricQuery
			out *api.ChartData
		)

		in = &api.UsageMetricQuery{}
		if err = c.BindQuery(in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse usage metric query")
		}

		if err = in.Validate(); err != nil {
			return api.Error(http.StatusUnprocessableEntity, err, "could not validate usage metric query")
		}

		// TODO: Query usage activity from the database.
		if s.conf.Fixtures.Enabled {
			var data []byte
			if data, err = os.ReadFile(s.conf.Fixtures.UsageActivity); err != nil {
				return api.Error(http.StatusInternalServerError, err, "could not read usage activity fixture")
			}

			var charts map[string]*api.ChartData
			if err = json.Unmarshal(data, &charts); err != nil {
				return api.Error(http.StatusInternalServerError, err, "could not unmarshal usage activity fixture")
			}

			var ok bool
			if out, ok = charts[in.Metric.String()]; !ok {
				return api.Error(http.StatusNotFound, errors.New("usage activity not found"), "usage activity not found")
			}
		} else {
			out = &api.ChartData{
				Name: in.Metric.String(),
			}
		}

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})

		return nil
	}
}

func (s *Server) PerformanceMetrics(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err   error
			usage *models.Usage
			out   *api.PerformanceMetrics
		)

		// Retrieve performance metrics. If the global metrics do not exist, then a
		// zero-value is returned.
		if usage, err = s.store.RetrieveUsage(ctx, config.GlobalUsageMetricsID); err != nil {
			if errors.Is(err, tidal.ErrNotFound) {
				usage = &models.Usage{}
			} else {
				return s.ReplyStoreError(err, resource.UsageMetrics)
			}
		}

		out = api.NewPerformanceMetrics(usage)
		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: scene.New(c).WithAPIData(out),
		})

		return nil
	}
}
