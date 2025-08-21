package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

func (s *Server) ProfilePage(c *gin.Context) {
	c.HTML(http.StatusOK, "workspace/profile/index.html", scene.New(c))
}

func (s *Server) AccountPage(c *gin.Context) {
	c.HTML(http.StatusOK, "workspace/profile/account.html", scene.New(c))
}

func (s *Server) DeleteAccount(c *gin.Context) {
	c.HTML(http.StatusOK, "workspace/profile/delete.html", scene.New(c))
}
