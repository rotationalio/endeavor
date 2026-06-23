package server

import "github.com/gin-gonic/gin"

// setupV2Routes registers the JSON-only APIv2 route groups.
func (s *Server) setupV2Routes(authenticate gin.HandlerFunc) {
	// Unauthenticated APIv2 routes.
	v2o := s.router.Group("/v2")
	{
		v2o.GET("/status", s.Status)
	}

	// Authenticated APIv2 routes.
	v2 := s.router.Group("/v2", authenticate)
	{
		// Providers endpoints.
		providers := v2.Group("/providers")
		{
			// TODO: these are stubs:
			providers.GET("", s.v2TODO("GET /v2/providers"))
			providers.POST("", s.v2TODO("POST /v2/providers"))
			providers.GET("/:id", s.v2TODO("GET /v2/providers/:id"))
			providers.PUT("/:id", s.v2TODO("PUT /v2/providers/:id"))
			providers.DELETE("/:id", s.v2TODO("DELETE /v2/providers/:id"))
			providers.GET("/:id/models", s.v2TODO("GET /v2/providers/:id/models"))
		}

		// Models endpoints.
		models := v2.Group("/models")
		{
			// TODO: these are stubs:
			models.GET("", s.v2TODO("GET /v2/models"))
			models.POST("", s.v2TODO("POST /v2/models"))
			models.GET("/:id", s.v2TODO("GET /v2/models/:id"))
			models.PUT("/:id", s.v2TODO("PUT /v2/models/:id"))
			models.DELETE("/:id", s.v2TODO("DELETE /v2/models/:id"))
		}

		// Licenses endpoints.
		licenses := v2.Group("/licenses")
		{
			// TODO: these are stubs:
			licenses.GET("", s.v2TODO("GET /v2/licenses"))
			licenses.POST("", s.v2TODO("POST /v2/licenses"))
			licenses.GET("/:id", s.v2TODO("GET /v2/licenses/:id"))
			licenses.PUT("/:id", s.v2TODO("PUT /v2/licenses/:id"))
			licenses.DELETE("/:id", s.v2TODO("DELETE /v2/licenses/:id"))
		}

		// TODO: add more endpoints here.
	}
}
