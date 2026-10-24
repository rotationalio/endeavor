package mcp

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/trace"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

// Reads, validates, and applies an authenticated partial runtime update.
func patchConfigHandler(c *gin.Context) {
	_, _, spanEnd := teltrace.StartSpan(c.Request.Context(), tracer, "mcp.config.patch",
		trace.WithAttributes(teltrace.HTTPHandlerSpanAttrs(c)...),
	)
	var err error
	defer func() { spanEnd("MCP config updated", err) }()

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
	var patch runtimePatch
	if err = c.ShouldBindJSON(&patch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err = patch.validate(); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	packageState.Lock()
	runtime := packageState.options
	if runtime == nil {
		packageState.Unlock()
		err = ErrServerNotInitialized
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": ErrServerNotInitialized.Error()})
		return
	}

	runtime.patch(patch)

	options := runtime.Clone()
	for _, server := range packageState.servers {
		server.syncTools(options)
	}

	packageState.Unlock()
	c.JSON(http.StatusOK, options)
}
