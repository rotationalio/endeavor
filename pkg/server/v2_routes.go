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
			agents.GET("", Handler("api.v2.listAgents", s.ListAgents))
			agents.POST("", Handler("api.v2.createAgent", s.CreateAgent))
			agents.GET("/:id", Handler("api.v2.retrieveAgent", s.RetrieveAgent(agentDetailTemplate)))
			agents.GET("/:id/edit", Handler("api.v2.editAgent", s.RetrieveAgent(agentEditTemplate)))
			agents.PUT("/:id", Handler("api.v2.updateAgent", s.UpdateAgent))
			agents.DELETE("/:id", Handler("api.v2.deleteAgent", s.DeleteAgent))
			agents.GET("/:id/tasks", Handler("api.v2.listTasks", s.ListTasks))
			agents.POST("/:id/tasks", Handler("api.v2.createTask", s.CreateTask))
		}

		environments := v2.Group("/environments")
		{
			environments.GET("", Handler("api.v2.listEnvironments", s.ListEnvironments))
			environments.POST("", Handler("api.v2.createEnvironment", s.CreateEnvironment))
			environments.GET("/:id", Handler("api.v2.retrieveEnvironment", s.RetrieveEnvironment))
			environments.PUT("/:id", Handler("api.v2.updateEnvironment", s.UpdateEnvironment))
			environments.DELETE("/:id", Handler("api.v2.deleteEnvironment", s.DeleteEnvironment))
		}

		// TODO: why do we need a patch option for experiments?
		// TODO: do we need experiment options?
		// TODO: add list generations endpoint for the experiment
		experiments := v2.Group("/experiments")
		{
			experiments.GET("/:id", Handler("api.v2.retrieveExperiment", s.RetrieveExperiment(experimentDetailTemplate)))
			experiments.PUT("/:id", Handler("api.v2.updateExperiment", s.UpdateExperiment))
			experiments.PATCH("/:id", Handler("api.v2.updateExperiment", s.UpdateExperiment))
			experiments.DELETE("/:id", Handler("api.v2.deleteExperiment", s.DeleteExperiment))
			experiments.GET("/:id/edit", Handler("api.v2.editExperimentForm", s.RetrieveExperiment(experimentEditTemplate)))
			experiments.GET("/:id/delete", Handler("api.v2.deleteExperimentModal", s.RetrieveExperiment(experimentDeleteTemplate)))
			experiments.GET("/:/id/clone", Handler("api.v2.cloneExperiment", s.CloneExperiment))
			experiments.GET("/:id/scores", Handler("api.v2.listExperimentScores", s.ExperimentScores))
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

		licenses := v2.Group("/licenses")
		{
			licenses.GET("", Handler("api.v2.listLicenses", s.ListLicenses))
			licenses.POST("", Handler("api.v2.createLicense", s.CreateLicense))
			licenses.GET("/:id", Handler("api.v2.retrieveLicense", s.RetrieveLicense))
			licenses.PUT("/:id", Handler("api.v2.updateLicense", s.UpdateLicense))
			licenses.DELETE("/:id", Handler("api.v2.deleteLicense", s.DeleteLicense))
		}

		media := v2.Group("/media")
		{
			media.GET("", Handler("api.v2.listMedia", s.ListMedia))
			media.POST("", Handler("api.v2.createMedia", s.CreateMedia))
			media.GET("/:id", Handler("api.v2.retrieveMedia", s.RetrieveMedia))
			media.PUT("/:id", Handler("api.v2.updateMedia", s.UpdateMedia))
			media.DELETE("/:id", Handler("api.v2.deleteMedia", s.DeleteMedia))
		}

		models := v2.Group("/models")
		{
			models.GET("", Handler("api.v2.listModels", s.ListModels))
			models.POST("", Handler("api.v2.createModel", s.CreateModel))
			models.GET("/:id", Handler("api.v2.retrieveModel", s.RetrieveModel))
			models.PUT("/:id", Handler("api.v2.updateModel", s.UpdateModel))
			models.DELETE("/:id", Handler("api.v2.deleteModel", s.DeleteModel))
		}

		notifications := v2.Group("/notifications")
		{
			notifications.GET("", Handler("api.v2.listNotifications", s.ListNotifications))
			notifications.POST("", Handler("api.v2.createNotification", s.CreateNotification))
			notifications.GET("/:id", Handler("api.v2.retrieveNotification", s.RetrieveNotification))
			notifications.PUT("/:id", Handler("api.v2.updateNotification", s.UpdateNotification))
			notifications.PATCH("/:id/read", Handler("api.v2.updateNotificationRead", s.UpdateNotificationRead))
			notifications.DELETE("/:id", Handler("api.v2.deleteNotification", s.DeleteNotification))
		}

		providers := v2.Group("/providers")
		{
			providers.GET("", Handler("api.v2.listProviders", s.ListProviders))
			providers.POST("", Handler("api.v2.createProvider", s.CreateProvider))
			providers.GET("/:id", Handler("api.v2.retrieveProvider", s.RetrieveProvider(providerDetailTemplate)))
			providers.GET("/:id/edit", Handler("api.v2.editProvider", s.RetrieveProvider(providerEditTemplate)))
			providers.GET("/:id/delete", Handler("api.v2.deleteProviderModal", s.RetrieveProvider(providerDeleteTemplate)))
			providers.PUT("/:id", Handler("api.v2.updateProvider", s.UpdateProvider))
			providers.PATCH("/:id/status/:status", Handler("api.v2.updateProviderStatus", s.UpdateProviderStatus))
			providers.DELETE("/:id", Handler("api.v2.deleteProvider", s.DeleteProvider))

			providers.GET("/:id/models", Handler("api.v2.listProviderModels", s.ListProviderModels))

			providers.GET("/:id/credentials", Handler("api.v2.listProviderCredentials", s.ListProviderCredentials))
			providers.POST("/:id/credentials", Handler("api.v2.createProviderCredential", s.CreateProviderCredential))
			providers.GET("/:id/credentials/:secret_id/delete", Handler("api.v2.deleteProviderCredentialModal", s.RetrieveProviderCredential(providerCredentialDeleteTemplate)))
			providers.PUT("/:id/credentials/:secret_id", Handler("api.v2.updateProviderCredential", s.UpdateProviderCredential))
			providers.DELETE("/:id/credentials/:secret_id", Handler("api.v2.deleteProviderCredential", s.DeleteProviderCredential))

			providers.GET("/types", Handler("api.v2.listProviderTypes", s.ListProviderTypes))
		}

		schemas := v2.Group("/schemas")
		{
			schemas.GET("", Handler("api.v2.listSchemas", s.ListSchemas))
			schemas.POST("", Handler("api.v2.createSchema", s.CreateSchema))
			schemas.GET("/:id", Handler("api.v2.retrieveSchema", s.RetrieveSchema))
			schemas.PUT("/:id", Handler("api.v2.updateSchema", s.UpdateSchema))
			schemas.DELETE("/:id", Handler("api.v2.deleteSchema", s.DeleteSchema))
		}

		tasks := v2.Group("/tasks")
		{
			tasks.GET("/:id", Handler("api.v2.retrieveTask", s.RetrieveTask(taskDetailTemplate)))
			tasks.GET("/:id/edit", Handler("api.v2.editTaskForm", s.RetrieveTask(taskEditTemplate)))
			tasks.GET("/:id/delete", Handler("api.v2.deleteTaskModal", s.RetrieveTask(taskDeleteTemplate)))
			tasks.PUT("/:id", Handler("api.v2.updateTask", s.UpdateTask))
			tasks.DELETE("/:id", Handler("api.v2.deleteTask", s.DeleteTask))

			experiments.GET("/:id/experiments", Handler("api.v2.listExperiments", s.ListExperiments))
			experiments.POST("/:id/experiments", Handler("api.v2.createExperiment", s.CreateExperiment))
		}

		users := v2.Group("/users")
		{
			users.GET("", Handler("api.v2.listUsers", s.ListUsers))
			users.POST("", Handler("api.v2.createUser", s.QuarterdeckProxyHandler()))
			users.GET("/:id", Handler("api.v2.retrieveUser", s.QuarterdeckProxyHandler()))
			users.PUT("/:id", Handler("api.v2.updateUser", s.QuarterdeckProxyHandler()))
			users.DELETE("/:id", Handler("api.v2.deleteUser", s.QuarterdeckProxyHandler()))
			users.POST("/:id/password", Handler("api.v2.updateUserPassword", s.QuarterdeckProxyHandler()))

			// Webhooks for Quarterdeck to sync users
			users.POST("/sync", Handler("api.v2.syncUser", s.SyncUpdateOrCreateUser))
			users.DELETE("/sync/:id", Handler("api.v2.syncUserDelete", s.SyncDeleteUser))
		}
	}
}
