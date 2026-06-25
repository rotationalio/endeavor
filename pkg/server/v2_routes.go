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
			models.GET("", Handler("api.v2.listModels", s.ListModels))
			models.POST("", Handler("api.v2.createModel", s.CreateModel))
			models.GET("/:id", Handler("api.v2.retrieveModel", s.RetrieveModel))
			models.PUT("/:id", Handler("api.v2.updateModel", s.UpdateModel))
			models.DELETE("/:id", Handler("api.v2.deleteModel", s.DeleteModel))
		}

		licenses := v2.Group("/licenses")
		{
			licenses.GET("", Handler("api.v2.listLicenses", s.ListLicenses))
			licenses.POST("", Handler("api.v2.createLicense", s.CreateLicense))
			licenses.GET("/:id", Handler("api.v2.retrieveLicense", s.RetrieveLicense))
			licenses.PUT("/:id", Handler("api.v2.updateLicense", s.UpdateLicense))
			licenses.DELETE("/:id", Handler("api.v2.deleteLicense", s.DeleteLicense))
		}
	}
}
