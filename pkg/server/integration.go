package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v1"
)

func (s *Server) ListIntegrations(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.Error("not implemented"))
}

func (s *Server) CreateIntegration(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.Error("not implemented"))
}

func (s *Server) GetIntegration(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.Error("not implemented"))
}

func (s *Server) UpdateIntegration(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.Error("not implemented"))
}

func (s *Server) DeleteIntegration(c *gin.Context) {
	c.JSON(http.StatusNotImplemented, api.Error("not implemented"))
}
