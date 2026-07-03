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
			agents.GET("", Handler("api.v2.listAgents", s.AgentList))
			agents.POST("", Handler("api.v2.createAgent", s.AgentCreate))
			agents.GET("/:id", Handler("api.v2.retrieveAgent", s.AgentRetrieve(agentDetailTemplate)))
			agents.GET("/:id/edit", Handler("api.v2.editAgent", s.AgentRetrieve(agentEditTemplate)))
			agents.PUT("/:id", Handler("api.v2.updateAgent", s.AgentUpdate))
			agents.DELETE("/:id", Handler("api.v2.deleteAgent", s.AgentDelete))
		}

		providers := v2.Group("/providers")
		{
			providers.GET("", Handler("api.v2.listProviders", s.ListProviders))
			providers.POST("", Handler("api.v2.createProvider", s.CreateProvider))
			providers.GET("/:id", Handler("api.v2.retrieveProvider", s.RetrieveProvider))
			providers.PUT("/:id", Handler("api.v2.updateProvider", s.UpdateProvider))
			providers.DELETE("/:id", Handler("api.v2.deleteProvider", s.DeleteProvider))
			providers.GET("/:id/models", Handler("api.v2.listProviderModels", s.ListProviderModels))
			providers.POST("/:id/set-credentials", Handler("api.v2.setProviderCredentials", s.SetProviderCredentials))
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

		schemas := v2.Group("/schemas")
		{
			schemas.GET("", Handler("api.v2.listSchemas", s.ListSchemas))
			schemas.POST("", Handler("api.v2.createSchema", s.CreateSchema))
			schemas.GET("/:id", Handler("api.v2.retrieveSchema", s.RetrieveSchema))
			schemas.PUT("/:id", Handler("api.v2.updateSchema", s.UpdateSchema))
			schemas.DELETE("/:id", Handler("api.v2.deleteSchema", s.DeleteSchema))
		}

		generations := v2.Group("/generations")
		{
			generations.GET("", Handler("api.v2.listGenerations", s.ListGenerations))
			generations.POST("", Handler("api.v2.createGeneration", s.CreateGeneration))
			generations.GET("/:id", Handler("api.v2.retrieveGeneration", s.RetrieveGeneration))
			generations.PUT("/:id", Handler("api.v2.updateGeneration", s.UpdateGeneration))
			generations.DELETE("/:id", Handler("api.v2.deleteGeneration", s.DeleteGeneration))

			// TODO: add "/:id/media" subroutes after v2 media endpoints land.
			// Use parent-relation helpers similar to provider/models to avoid duplicated wiring.
		}
	}
}
