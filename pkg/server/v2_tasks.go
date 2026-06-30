package server

import (
	"context"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/errors"
)

func (s *Server) ListTasks(ctx context.Context, c *gin.Context) *errors.HTTPError {
	return nil
}

func (s *Server) CreateTask(ctx context.Context, c *gin.Context) *errors.HTTPError {
	return nil
}

func (s *Server) RetrieveTask(ctx context.Context, c *gin.Context) *errors.HTTPError {
	return nil
}

func (s *Server) UpdateTask(ctx context.Context, c *gin.Context) *errors.HTTPError {
	return nil
}

func (s *Server) DeleteTask(ctx context.Context, c *gin.Context) *errors.HTTPError {
	return nil
}
