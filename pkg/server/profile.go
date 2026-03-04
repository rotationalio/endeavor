package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

func (s *Server) ProfilePage(c *gin.Context) {
	_, span := Span(c, "ui.profilePage")
	defer span.End()

	c.HTML(http.StatusOK, "workspace/profile/index.html", scene.New(c))
}

func (s *Server) AccountPage(c *gin.Context) {
	_, span := Span(c, "ui.accountPage")
	defer span.End()

	c.HTML(http.StatusOK, "workspace/profile/account.html", scene.New(c))
}

func (s *Server) DeleteAccount(c *gin.Context) {
	_, span := Span(c, "ui.deleteAccount")
	defer span.End()

	c.HTML(http.StatusOK, "workspace/profile/delete.html", scene.New(c))
}
