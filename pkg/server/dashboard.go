package server

import (
	"context"
	"net/http"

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

		data := scene.New(c).WithAPIData(out)
		data["Period"] = in.Period
		data["Start"] = in.Start.UTC()
		data["End"] = in.End.UTC()

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: data,
		})

		return nil
	}
}

func (s *Server) UsageActivity(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		var (
			err error
			in  *api.UsageMetricQuery
			out *api.UsageMetrics
		)

		in = &api.UsageMetricQuery{}
		if err = c.BindQuery(in); err != nil {
			return api.Error(http.StatusBadRequest, err, "could not parse usage metric query")
		}

		if err = in.Validate(); err != nil {
			return api.Error(http.StatusUnprocessableEntity, err, "could not validate usage metric query")
		}

		// TODO: Query usage activity from the database and remove mock agents.
		out = &api.UsageMetrics{
			Agents: []*api.AgentUsage{
				{
					Name:  "RFP Assistant",
					Share: 34.4,
					UsageInfo: api.UsageInfo{
						EstimatedCost: 2.85,
						TotalTokens:   3200000,
						Generations:   945,
					},
				},
				{
					Name:  "Support Triage",
					Share: 28.1,
					UsageInfo: api.UsageInfo{
						EstimatedCost: 2.33,
						TotalTokens:   2450000,
						Generations:   712,
					},
				},
				{
					Name:  "Contract Reviewer",
					Share: 21.5,
					UsageInfo: api.UsageInfo{
						EstimatedCost: 1.78,
						TotalTokens:   1890000,
						Generations:   530,
					},
				},
			},
			Charts: []*api.ChartData{
				{Name: in.Metric.String()},
			},
		}

		data := scene.New(c).WithAPIData(out)
		data["Start"] = in.Start.UTC()
		data["End"] = in.End.UTC()
		data["Metric"] = in.Metric.String()

		c.Negotiate(http.StatusOK, gin.Negotiate{
			Offered:  []string{binding.MIMEJSON, binding.MIMEHTML},
			Data:     out,
			HTMLName: htmlName,
			HTMLData: data,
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
