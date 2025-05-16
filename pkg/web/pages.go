package web

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *Server) Homepage(c *gin.Context) {
	c.HTML(http.StatusOK, "pages/home/index.html", gin.H{"title": "Home"})
}
