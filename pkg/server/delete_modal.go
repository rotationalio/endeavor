package server

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/web/scene"
)

func (s *Server) DeleteModalView(c *gin.Context, resource, name, path string) {
	ctx := scene.New(c)
	ctx["Resource"] = resource
	ctx["Name"] = name
	ctx["Path"] = path

	c.HTML(http.StatusOK, "partials/components/delete_modal.html", ctx)
}
