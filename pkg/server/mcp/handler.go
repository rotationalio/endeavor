package mcp

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Reads, validates, and applies an authenticated partial runtime update.
func patchConfigHandler(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	var patch runtimePatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := patch.validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	packageState.Lock()
	runtime := packageState.options
	if runtime == nil {
		packageState.Unlock()
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": ErrServerNotInitialized.Error()})
		return
	}

	runtime.patch(patch)

	for _, server := range packageState.servers {
		server.syncTools()
	}

	options := runtime.Clone()
	packageState.Unlock()
	c.JSON(http.StatusOK, options)
}
