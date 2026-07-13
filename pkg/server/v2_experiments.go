package server

import (
	"context"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/errors"
)

// Lists all experiments for the task defined by the URL path component.
func (s *Server) ListExperiments(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return nil
}

func (s *Server) CreateExperiment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return nil
}

const (
	experimentDetailTemplate = "studio/experiments/partials/single.html"
	experimentEditTemplate   = "studio/experiments/partials/draft.html"
	experimentDeleteTemplate = "components/modals/delete.html"
)

func (s *Server) RetrieveExperiment(htmlName string) HandlerFunc {
	return func(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
		return nil
	}
}

func (s *Server) UpdateExperiment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return nil
}

func (s *Server) DeleteExperiment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return nil
}

func (s *Server) CloneExperiment(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return nil
}

func (s *Server) ExperimentScores(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	return nil
}
