package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) Homepage(c *gin.Context) {
	c.HTML(http.StatusOK, "pages/home/index.html", gin.H{"title": "Home"})
}

func (s *Server) ExperimentsList(c *gin.Context) {
	c.HTML(http.StatusOK, "pages/experiments/list.html", gin.H{"title": "Experiments list"})
}

func (s *Server) ExperimentsCreate(c *gin.Context) {
	c.HTML(http.StatusOK, "pages/experiments/create.html", gin.H{"title": "Experiments form"})
}
