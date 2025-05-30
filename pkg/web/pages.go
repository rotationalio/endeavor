package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rotationalio/endeavor/pkg/web/htmx"
	"github.com/rotationalio/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

func (s *Server) Homepage(c *gin.Context) {
	c.HTML(http.StatusOK, "pages/home/index.html", gin.H{"title": "Home"})
}

func (s *Server) ExperimentsPage(c *gin.Context) {
	c.HTML(http.StatusOK, "pages/experiments/index.html", gin.H{"title": "Experiments"})
}

func (s *Server) ExperimentsCreate(c *gin.Context) {
	c.HTML(http.StatusOK, "pages/experiments/create.html", gin.H{"title": "Experiments form"})
}

func (s *Server) ExperimentDetailPage(c *gin.Context) {
	id := c.Param("id")

	if _, err := ulid.Parse(id); err != nil {
		htmx.Redirect(c, http.StatusBadRequest, "/not-found")
		return
	}

	ctx := scene.New(c)
	ctx["ID"] = id
	c.HTML(http.StatusOK, "pages/experiments/detail.html", ctx)
}
