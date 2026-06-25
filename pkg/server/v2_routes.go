package server

// APIv2 route registration.

import "github.com/gin-gonic/gin"

//=============================================================================
// APIv2 Routes
//=============================================================================

// setupV2Routes registers the JSON-only APIv2 route groups.
func (s *Server) setupV2Routes(authenticate gin.HandlerFunc) {
	v2o := s.router.Group("/v2")
	{
		v2o.GET("/status", s.Status)
	}

	v2 := s.router.Group("/v2", authenticate)
	{
		agents := v2.Group("/agents")
		{
			agents.GET("", s.AgentList)
			agents.POST("", s.AgentCreate)
			agents.GET("/:id", s.AgentRetrieve)
			agents.PUT("/:id", s.AgentUpdate)
			agents.DELETE("/:id", s.AgentDelete)
		}

		providers := v2.Group("/providers")
		{
			providers.GET("", s.ListProviders)
			providers.POST("", s.CreateProvider)
			providers.GET("/:id", s.RetrieveProvider)
			providers.PUT("/:id", s.UpdateProvider)
			providers.DELETE("/:id", s.DeleteProvider)
			providers.GET("/:id/models", s.ListProviderModels)
		}

		models := v2.Group("/models")
		{
			models.GET("", s.ListModels)
			models.POST("", s.CreateModel)
			models.GET("/:id", s.RetrieveModel)
			models.PUT("/:id", s.UpdateModel)
			models.DELETE("/:id", s.DeleteModel)
		}

		licenses := v2.Group("/licenses")
		{
			licenses.GET("", s.ListLicenses)
			licenses.POST("", s.CreateLicense)
			licenses.GET("/:id", s.RetrieveLicense)
			licenses.PUT("/:id", s.UpdateLicense)
			licenses.DELETE("/:id", s.DeleteLicense)
		}
	}
}
