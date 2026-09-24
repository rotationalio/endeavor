package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

func (s *Server) ProfilePage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.profilePage")
	defer func() { spanEnd("rendered profile page", nil) }()

	c.HTML(http.StatusOK, "workspace/profile/index.html", scene.New(c))
}

func (s *Server) AccountPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.accountPage")
	defer func() { spanEnd("rendered account page", nil) }()

	c.HTML(http.StatusOK, "workspace/profile/account.html", scene.New(c).WithQuarterdeck(s.conf.Auth.QuarterdeckURL, s.conf.Auth.QuarterdeckCSRFNamespace))
}

func (s *Server) DeleteAccount(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.deleteAccount")
	defer func() { spanEnd("rendered delete account page", nil) }()

	c.HTML(http.StatusOK, "workspace/profile/delete.html", scene.New(c))
}
