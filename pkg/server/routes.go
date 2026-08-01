package server

// IMPORTANT: Route paths and slug conflicts
//
// Many API resources are addressed by slug or ULID in a path segment such as
// /v2/providers/:id. Gin matches routes in registration order, so a provider
// whose slug is "types" would otherwise be retrieved by GET /providers/types
// instead of the static types handler.
//
// We avoid that in two ways:
//
//  1. Registration order — register fixed path segments (no slug/ULID param)
//     before parameterized routes. Examples: /providers/types and
//     /providers/default before /providers/:id; /integrations/options and
//     /integrations/card before /integrations/:id; /credentials/default before
//     /credentials/:secret_id.
//
//  2. Reserved slugs — pkg/slugify blocks slugs that collide with those static
//     segments (see pkg/slugify.reserved). Auto-generated slugs are escaped via
//     DefaultMod; explicit slugs are rejected at validation. pkg/store/slug.go
//     treats reserved slugs like taken slugs when generating unique values.
//
// When adding a new static segment under a slug-addressable resource, register it
// above /:id (or the relevant param) and add the segment to pkg/slugify.

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/horizon/archive"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/server/horizon"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/web"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/gimlet/logger"
	"go.rtnl.ai/gimlet/secure"
	"go.rtnl.ai/x/rlog"
)

// Sets up the server's middleware and routes.
func (s *Server) setupRoutes() (err error) {
	// Setup HTML template renderer.
	// NOTE: this mut be run before any routes are created to support cached static
	// HTML templates that are rendered from configuration or in memory data.
	if s.router.HTMLRender, err = web.NewRender(web.Templates()); err != nil {
		return err
	}

	// Create observability middleware
	var observability gin.HandlerFunc
	if observability, err = telemetry.Middleware(); err != nil {
		return err
	}

	// Application Middleware
	// NOTE: ordering is important to how middleware is handled
	middlewares := []gin.HandlerFunc{
		// o11y should be on the outside so we can record the correct latency of requests
		// NOTE: o11y panics will not recover due to middleware ordering.
		observability,

		// Right after o11y: still inside its span when post-Next enrichment runs; c.Next runs auth.
		telemetry.EnrichHTTPSpanWithUserAttributes(),

		// Panic recovery middleware
		gin.Recovery(),

		// Optional logging middleware
		logger.Logger(ServiceName, pkg.Version(false)),

		// Security middleware sets security policy headers
		secure.Secure(&s.conf.Secure),

		// Return unavailable if the server is in maintenance mode
		s.Maintenance(),

		// CORS configuration allows the front-end to make cross-origin requests
		cors.New(s.conf.CORS()),

		// Session middleware keeps track of application state in cookies
		scene.Middleware(s.conf.CookieDomain()),
	}

	// Kubernetes liveness probes added before middleware.
	s.router.GET("/healthz", gin.WrapF(s.Healthz))
	s.router.GET("/livez", gin.WrapF(s.Healthz))
	s.router.GET("/readyz", gin.WrapF(s.Readyz))

	// Add the middleware to the router
	for _, middleware := range middlewares {
		if middleware != nil {
			s.router.Use(middleware)
		}
	}

	// Instantiate authentication middleware
	var authenticate gin.HandlerFunc
	if authenticate, err = auth.Authenticate(s.auth); err != nil {
		return err
	}
	s.authenticate = authenticate // save the middleware for regenerating horizon task loader routes

	// CSRF protection middleware
	// csrf := csrf.DoubleCookie(s.csrf)

	// NotFound and NotAllowed routes
	s.router.NoRoute(s.NotFound)
	s.router.NoMethod(s.NotAllowed)

	// Error routes
	s.router.GET("/not-found", s.NotFound)
	s.router.GET("/not-allowed", s.NotAllowed)
	s.router.GET("/error", s.InternalError)

	// Static Files (if enabled)
	if s.conf.Static.Serve {
		s.router.StaticFS(s.conf.Static.URL, http.FS(os.DirFS(s.conf.Static.Root)))
	}

	// Web UI Routes (Unauthenticated)
	uio := s.router.Group("")
	{
		uio.GET("/login", s.LoginPage)

		// UI for forgot/reset password
		uio.GET("/forgot-password", s.ForgotPasswordPage)
		uio.GET("/forgot-password/sent", s.ForgotPasswordSentPage)
		uio.GET("/reset-password", s.ResetPasswordPage)
	}

	// Web UI routes (authenticated)
	ui := s.router.Group("", authenticate)
	{
		ui.GET("/", s.Dashboard)
		ui.GET("/team", s.TeamPage)
		ui.GET("/settings", s.WorkspaceSettingsPage)
		ui.GET("/governance", s.GovernancePage)
		ui.GET("/providers/:id", s.ProviderDetailPage)
		ui.GET("/activity", s.ActivityPage)
		ui.GET("/data", s.DataPage)

		profile := ui.Group("/profile")
		{
			profile.GET("/", s.ProfilePage)
			profile.GET("/account", s.AccountPage)
			profile.GET("/delete", s.DeleteAccount)
		}

		registry := ui.Group("/registry")
		{
			registry.GET("", s.ModelRegistryPage)
			registry.GET("/:id", s.ModelDetailPage)
		}

		tools := ui.Group("/tools")
		{
			tools.GET("/", s.ToolsPage)
			tools.GET("/new", s.ToolCreatePage)
			tools.GET("/new/server", s.ToolCreateServerPage)
			tools.GET("/:id", s.ToolDetailPage)
			tools.GET("/:id/oauth", s.ToolOAuthPage)
		}

		compass := ui.Group("/compass")
		{
			compass.GET("/", s.CompassIndexPage)
			compass.GET("/tasks", s.CompassTasksPage)
			compass.GET("/testcases", s.CompassTestCasesPage)
			compass.GET("/experiments", s.CompassExperimentsPage)
			compass.GET("/team", s.CompassTeamPage)
		}

		// Studio routes are no-cached to prevent the browser from restoring them
		// from the back-forward cache (bfcache) without a new GET, which would
		// skip session re-binding. There is no path appended to these routes, it
		// is simply a logical grouping of routes that share the session context.
		studio := ui.Group("", addNoCacheHeaders())
		{
			agents := studio.Group("/agents")
			{
				agents.GET("/", s.AgentsPage)
				agents.GET("/:id", s.AgentsDetailPage)
			}

			experiments := studio.Group("/experiments")
			{
				experiments.GET("", Handler("ui.experimentsPage", s.ExperimentsPage))
				// experiments.GET("/create", s.ExperimentsCreate)
				experiments.GET("/:id/edit", s.ExperimentsEdit)
				experiments.GET("/:id", s.ExperimentsDetailPage)
			}

			evaluations := studio.Group("/evaluations")
			{
				evaluations.GET("", s.EvaluationsPage)
			}

			generations := studio.Group("/generations")
			{
				generations.GET("/:id", s.GenerationsDetailPage)
			}

			tasks := studio.Group("/tasks")
			{
				tasks.GET("", s.TasksPage)
				tasks.GET("/:id", s.TasksDetailPage)
			}

			studio.GET("/test-cases", Handler("ui.testCasesPage", s.TestCasesPage))
			studio.GET("/workflows", s.WorkflowsPage)
			studio.GET("/environments", s.EnvironmentsPage)
		}

		// Components routes are cached form-elements that are dynamically rendered.
		components := ui.Group("/components")
		{
			components.GET("/mimetypes/select", htmx.Only, Handler("ui.v2.mimeTypeOptions", s.SelectMimeType()))
		}

		// FIXME: (v2-store) re-enable docs UI routes after v2-only docs handlers are available.
	}

	// Unauthenticated API Routes
	// it was converted from v1 by copying the v1 routes and replacing "v1" with
	// "v2".
	v2o := s.router.Group("/v2")
	{
		// Status/Heartbeat endpoint
		v2o.GET("/status", s.Status)

		// Documentation routes
		v2o.GET("/docs/openapi.:ext", s.OpenAPI())
		v2o.GET("/docs", s.APIDocs)

		// Authentication proxy endpoint
		v2o.Any("/authenticate", Handler("api.v2.authenticate", s.QuarterdeckProxyHandler()))
		v2o.Any("/reauthenticate", Handler("api.v2.reauthenticate", s.QuarterdeckProxyHandler()))

		// Forgot/Reset password proxy endpoint
		v2o.Any("/forgot-password", Handler("api.v2.forgotPassword", s.QuarterdeckProxyHandler()))
		v2o.Any("/reset-password", Handler("api.v2.resetPassword", s.QuarterdeckProxyHandler()))

		// MCP integration OAuth redirect (browser; unauthenticated — validated via OAuth state server-side)
		v2o.GET(strings.TrimPrefix(mcp.IntegrationOAuthCallbackPath, "/v2"), s.MCPIntegrationOAuthCallback)

		// Temporary signed download links for Media rows
		v2o.GET("/media/secure/:filename", Handler("api.v2.serveSecureMedia", ServeSecureMedia))
	}

	// Authenticated APIv2 Routes.
	v2a := s.router.Group("/v2", authenticate)
	{
		// TODO: update backup/restore system
		// v2a.GET("/backup", s.FIXME)

		// Compass endpoint
		compass := v2a.Group("/compass")
		{
			compass.POST("/domain", Handler("api.v2.generateDomain", s.GenerateDomain(generateDomainTemplate)))
			compass.DELETE("/context", Handler("api.v2.deleteContext", s.DeleteContext(deleteContextTemplate)))
			compass.POST("/preview-agent", Handler("api.v2.generateAgentPreview", s.GenerateAgentPreview(previewAgentTemplate)))
			compass.POST("/tasks", Handler("api.v2.generateTasksAndMetrics", s.GenerateTasksAndMetrics(tasksAndMetricsTemplate)))
			compass.POST("/agents/:id/tasks", Handler("api.v2.createCompassAgentTasks", s.CreateCompassAgentTasks(testCasesTemplate)))
			compass.DELETE("/tasks", Handler("api.v2.deleteCompassAgentTask", s.DeleteCompassAgentTask(deleteTaskTemplate)))
			compass.DELETE("/metrics", Handler("api.v2.deleteCompassAgentMetric", s.DeleteCompassAgentMetric(deleteMetricTemplate)))
			compass.POST("/testcases", Handler("api.v2.generateTestCases", s.GenerateTestCases(testCasesListTemplate)))
			compass.POST("/testcases/batch", Handler("api.v2.createCompassTestCases", s.CreateCompassTestCases(experimentTemplate)))
			compass.DELETE("/testcases", Handler("api.v2.deleteCompassTestCases", s.DeleteCompassTestCases(deleteTestCaseTemplate)))
			compass.POST("/experiments", Handler("api.v2.generateExperiments", s.GenerateExperiments(experimentListTemplate)))
			compass.POST("/experiments/batch", Handler("api.v2.createCompassExperiments", s.CreateCompassExperiments))
			compass.GET("/models/options", Handler("api.v2.listModelsOptions", s.ListModelsOptions(modelOptionsTemplate)))
		}

		dashboard := v2a.Group("/dashboard")
		{
			dashboard.GET("/operations", Handler("api.v2.operationsMetrics", s.OperationsMetrics(operationsMetricsTemplate)))
			dashboard.GET("/usage", Handler("api.v2.usageMetrics", s.UsageMetrics(usageMetricsTemplate)))
			dashboard.GET("/performance", Handler("api.v2.performanceMetrics", s.PerformanceMetrics(performanceMetricsTemplate)))
		}

		agents := v2a.Group("/agents")
		{
			agents.GET("", Handler("api.v2.listAgents", s.ListAgents(agentListTemplate)))
			agents.GET("/dashboard", Handler("api.v2.listAgents", s.ListAgents(agentDashboardTemplate)))
			agents.POST("", Handler("api.v2.createAgent", s.CreateAgent))
			agents.GET("/:id", Handler("api.v2.retrieveAgent", s.RetrieveAgent(agentDetailTemplate)))
			agents.GET("/:id/edit", Handler("api.v2.editAgent", s.RetrieveAgent(agentEditTemplate)))
			agents.GET("/:id/delete", Handler("api.v2.deleteAgentModal", s.RetrieveAgent(agentDeleteTemplate)))
			agents.PUT("/:id", Handler("api.v2.updateAgent", s.UpdateAgent))
			agents.DELETE("/:id", Handler("api.v2.deleteAgent", s.DeleteAgent))
			agents.GET("/:id/tasks", Handler("api.v2.listTasks", s.ListTasks))
			agents.POST("/:id/tasks", Handler("api.v2.createTask", s.CreateTask))
			agents.GET("/:id/testcases", Handler("api.v2.listAgentTestCases", s.ListAgentTestCases))
		}

		environments := v2a.Group("/environments")
		{
			environments.GET("", Handler("api.v2.listEnvironments", s.ListEnvironments))
			environments.POST("", Handler("api.v2.createEnvironment", s.CreateEnvironment))
			environments.GET("/:id", Handler("api.v2.retrieveEnvironment", s.RetrieveEnvironment))
			environments.PUT("/:id", Handler("api.v2.updateEnvironment", s.UpdateEnvironment))
			environments.DELETE("/:id", Handler("api.v2.deleteEnvironment", s.DeleteEnvironment))
		}

		// TODO: add list generations endpoint for the experiment
		experiments := v2a.Group("/experiments")
		{
			experiments.GET("/:id", Handler("api.v2.retrieveExperiment", s.RetrieveExperiment(experimentDetailTemplate)))
			experiments.PUT("/:id", Handler("api.v2.updateExperiment", s.UpdateExperiment))
			experiments.PATCH("/:id", Handler("api.v2.patchExperiment", s.UpdateExperiment))
			experiments.DELETE("/:id", Handler("api.v2.deleteExperiment", s.DeleteExperiment))
			experiments.GET("/:id/edit", Handler("api.v2.editExperimentForm", s.RetrieveExperiment(experimentEditTemplate)))
			experiments.GET("/:id/delete", Handler("api.v2.deleteExperimentModal", s.RetrieveExperiment(experimentDeleteTemplate)))
			experiments.GET("/:id/clone", Handler("api.v2.cloneExperiment", s.CloneExperiment))
			experiments.GET("/:id/scores", Handler("api.v2.listExperimentScores", s.ExperimentScores))
			experiments.GET("/:id/testcases", Handler("api.v2.listExperimentTestCases", s.ListExperimentTestCases))

			experiments.POST("/:id/testcases", Handler("api.v2.updateExperimentTestCases", s.UpdateExperimentTestCases))

			comments := experiments.Group("/:id/comments")
			{
				comments.GET("", Handler("api.v2.listExperimentComments", s.ListExperimentComments))
				comments.POST("", Handler("api.v2.createExperimentComment", s.CreateExperimentComment))
				comments.PUT("/:commentID", Handler("api.v2.updateExperimentComment", s.UpdateExperimentComment))
				comments.DELETE("/:commentID", Handler("api.v2.deleteExperimentComment", s.DeleteExperimentComment))
			}
		}

		// Evaluations provides comparision utilities for experiments on task for the UI only.
		evaluations := v2a.Group("/evaluations", htmx.Only)
		{
			evaluations.GET("", Handler("api.v2.listEvaluations", s.ListEvaluations))
		}

		generations := v2a.Group("/generations")
		{
			generations.GET("", Handler("api.v2.listGenerations", s.ListGenerations))
			generations.GET("/:id", Handler("api.v2.retrieveGeneration", s.RetrieveGeneration))
			generations.DELETE("/:id", Handler("api.v2.deleteGeneration", s.DeleteGeneration))

			comments := generations.Group("/:id/comments")
			{
				comments.GET("", Handler("api.v2.listGenerationComments", s.ListGenerationComments))
				comments.POST("", Handler("api.v2.createGenerationComment", s.CreateGenerationComment))
				comments.PUT("/:commentID", Handler("api.v2.updateGenerationComment", s.UpdateGenerationComment))
				comments.DELETE("/:commentID", Handler("api.v2.deleteGenerationComment", s.DeleteGenerationComment))
			}

			// TODO: add "/:id/media" subroutes after v2 media endpoints land.
			// Use parent-relation helpers similar to provider/models to avoid duplicated wiring.
		}

		licenses := v2a.Group("/licenses")
		{
			licenses.GET("", Handler("api.v2.listLicenses", s.ListLicenses))
			licenses.GET("/:id", Handler("api.v2.retrieveLicense", s.RetrieveLicense))
		}

		models := v2a.Group("/models")
		{
			models.GET("", Handler("api.v2.listModels", s.ListModels))
			models.GET("/options", htmx.Only, Handler("api.v2.listModelOptions", s.ListModelOptions))

			governance := models.Group("/governance")
			{
				governance.GET("/types", htmx.Only, Handler("ui.v2.listGovernancePolicyTypes", s.ListGovernancePolicyTypes()))
				governance.GET("/types/:type", htmx.Only, Handler("ui.v2.retrieveGovernancePolicyTypeForm", s.RetrieveGovernancePolicyTypeForm()))

				// Register the ":id" endpoints after the "types" endpoints to avoid conflicts.
				governance.GET("", Handler("api.v2.listModelGovernancePolicies", s.ListModelGovernancePolicies(false)))
				governance.POST("", Handler("api.v2.createModelGovernancePolicy", s.CreateModelGovernancePolicy))
				governance.GET("/:id", Handler("api.v2.retrieveModelGovernancePolicy", s.RetrieveModelGovernancePolicy(modelGovernancePolicyDetailTemplate)))
				governance.GET("/:id/edit", Handler("api.v2.editModelGovernancePolicy", s.RetrieveModelGovernancePolicy(modelGovernancePolicyEditTemplate)))
				governance.GET("/:id/delete", Handler("api.v2.deleteModelGovernancePolicyModal", s.RetrieveModelGovernancePolicy(modelGovernancePolicyDeleteTemplate)))
				governance.PATCH("/:id", Handler("api.v2.patchModelGovernancePolicy", s.PatchModelGovernancePolicy))
				governance.DELETE("/:id", Handler("api.v2.deleteModelGovernancePolicy", s.DeleteModelGovernancePolicy))
			}

			// Register the ":id" endpoints after the "options"/"governance" endpoints to avoid conflicts.
			models.GET("/:id", Handler("api.v2.retrieveModel", s.RetrieveModel))
			models.GET("/:id/usage", Handler("api.v2.retrieveModelUsage", s.RetrieveModelUsage))
		}
		media := v2a.Group("/media")
		{
			media.GET("", Handler("api.v2.listMedia", s.ListMedia))
			media.POST("", Handler("api.v2.createMedia", s.CreateMedia))
			media.GET("/:id", Handler("api.v2.retrieveMedia", s.RetrieveMedia))
			media.GET(api.MediaDownloadPath, Handler("api.v2.downloadMedia", s.DownloadMedia))
			media.PATCH("/:id", Handler("api.v2.updateMedia", s.UpdateMedia))
			media.DELETE("/:id", Handler("api.v2.deleteMedia", s.DeleteMedia))
		}

		// UI notifications routes (no JSON API documentation)
		notifications := v2a.Group("/notifications", htmx.Only)
		{
			notifications.GET("", Handler("ui.v2.listNotifications", s.ListNotifications))
			notifications.POST("", Handler("ui.v2.markAllNotifications", s.MarkAllNotifications))
			notifications.GET("/:id", Handler("ui.v2.retrieveNotification", s.RetrieveNotification))
			notifications.PATCH("/:id", Handler("ui.v2.markNotification", s.MarkNotification))
			notifications.DELETE("/:id", Handler("ui.v2.deleteNotification", s.DeleteNotification))
		}

		// UI auth type routes (no JSON API documentation)
		authTypes := v2a.Group("/auth-types", htmx.Only)
		{
			authTypes.GET("/providers/:provider_type", Handler("ui.v2.listAuthTypes", s.ListAuthTypes()))
			authTypes.GET("/:auth_type", Handler("ui.v2.retrieveAuthTypeCredential", s.RetrieveAuthTypeCredential()))
		}

		providers := v2a.Group("/providers")
		{
			providers.GET("", Handler("api.v2.listProviders", s.ListProviders))
			providers.POST("", Handler("api.v2.createProvider", s.CreateProvider))
			providers.POST("/test-connectivity", Handler("api.v2.testProviderFormConnectivity", s.TestProviderFormConnectivity))
			providers.GET("/default", Handler("api.v2.retrieveDefaultProvider", s.RetrieveDefaultProvider))
			providers.GET("/types", htmx.Only, Handler("ui.v2.listProviderTypes", s.ListProviderTypes()))
			providers.GET("/types/:type", htmx.Only, Handler("ui.v2.retrieveProviderTypeDefaults", s.RetrieveProviderTypeDefaults()))

			providers.GET("/:id", Handler("api.v2.retrieveProvider", s.RetrieveProvider(providerDetailTemplate)))
			providers.GET("/:id/edit", Handler("api.v2.editProvider", s.RetrieveProvider(providerEditTemplate)))
			providers.GET("/:id/delete", Handler("api.v2.deleteProviderModal", s.RetrieveProvider(providerDeleteTemplate)))
			providers.GET("/:id/test-connectivity", Handler("api.v2.testProviderConnectivity", s.TestProviderConnectivity))
			providers.POST("/:id/refresh-catalog", Handler("api.v2.refreshProviderCatalog", s.RefreshProviderCatalog))
			providers.PUT("/:id", Handler("api.v2.updateProvider", s.UpdateProvider))
			providers.PATCH("/:id", Handler("api.v2.patchProvider", s.PatchProvider))
			providers.PATCH("/:id/status/:status", Handler("api.v2.updateProviderStatus", s.UpdateProviderStatus))
			providers.DELETE("/:id", Handler("api.v2.deleteProvider", s.DeleteProvider))

			providers.GET("/:id/models", Handler("api.v2.listProviderModels", s.ListProviderModels))
			providers.GET("/:id/models/governance", Handler("api.v2.listProviderModelGovernancePolicies", s.ListModelGovernancePolicies(true)))

			providers.GET("/:id/credentials", Handler("api.v2.listProviderCredentials", s.ListProviderCredentials))
			providers.POST("/:id/credentials", Handler("api.v2.createProviderCredential", s.CreateProviderCredential))
			providers.GET("/:id/credentials/default", Handler("api.v2.retrieveDefaultProviderCredential", s.RetrieveDefaultProviderCredential))
			providers.GET("/:id/credentials/:secret_id/test-connectivity", Handler("api.v2.testProviderCredentialConnectivity", s.TestProviderCredentialConnectivity))
			providers.GET("/:id/credentials/:secret_id/delete", Handler("api.v2.deleteProviderCredentialModal", s.RetrieveProviderCredential(providerCredentialDeleteTemplate)))
			providers.PUT("/:id/credentials/:secret_id", Handler("api.v2.updateProviderCredential", s.UpdateProviderCredential))
			providers.PATCH("/:id/credentials/:secret_id", Handler("api.v2.patchProviderCredential", s.PatchProviderCredential))
			providers.DELETE("/:id/credentials/:secret_id", Handler("api.v2.deleteProviderCredential", s.DeleteProviderCredential))
		}

		integrations := v2a.Group("/integrations")
		{
			integrations.GET("", Handler("api.v2.listIntegrations", s.ListIntegrations))
			integrations.POST("", Handler("api.v2.createIntegration", s.CreateIntegration))
			integrations.GET("/options", Handler("api.v2.listIntegrationOptions", s.ListIntegrationOptions))
			integrations.GET("/card", Handler("api.v2.integrationCard", s.IntegrationCard))
			integrations.GET("/:id", Handler("api.v2.retrieveIntegration", s.RetrieveIntegration))
			integrations.PUT("/:id", Handler("api.v2.updateIntegration", s.UpdateIntegration))
			integrations.DELETE("/:id", Handler("api.v2.deleteIntegration", s.DeleteIntegration))
			integrations.GET("/:id/refresh", Handler("api.v2.refreshIntegration", s.RefreshIntegration))

			integrations.POST("/:id/oauth/begin", Handler("api.v2.integrationOAuthBegin", s.PostIntegrationOAuthBegin))
			integrations.POST("/:id/oauth/cancel", Handler("api.v2.integrationOAuthCancel", s.PostIntegrationOAuthCancel))
			integrations.GET("/:id/oauth/status", Handler("api.v2.integrationOAuthStatus", s.GetIntegrationOAuthStatus))
		}

		schemas := v2a.Group("/schemas")
		{
			schemas.GET("", Handler("api.v2.listSchemas", s.ListSchemas))
			schemas.POST("", Handler("api.v2.createSchema", s.CreateSchema))
			schemas.GET("/:id", Handler("api.v2.retrieveSchema", s.RetrieveSchema))
			schemas.PUT("/:id", Handler("api.v2.updateSchema", s.UpdateSchema))
			schemas.DELETE("/:id", Handler("api.v2.deleteSchema", s.DeleteSchema))
		}

		tasks := v2a.Group("/tasks")
		{
			tasks.GET("/:id", Handler("api.v2.retrieveTask", s.RetrieveTask(taskDetailTemplate)))
			tasks.GET("/:id/edit", htmx.Only, Handler("api.v2.editTaskForm", s.RetrieveTask(taskEditTemplate)))
			tasks.GET("/:id/delete", htmx.Only, Handler("api.v2.deleteTaskModal", s.RetrieveTask(taskDeleteTemplate)))
			tasks.PUT("/:id", Handler("api.v2.updateTask", s.UpdateTask))
			tasks.DELETE("/:id", Handler("api.v2.deleteTask", s.DeleteTask))

			tasks.GET("/:id/experiments", Handler("api.v2.listExperiments", s.ListExperiments))
			tasks.POST("/:id/experiments", Handler("api.v2.createExperiment", s.CreateExperiment))

			tasks.GET("/:id/testcases", Handler("api.v2.listTaskTestCases", s.ListTaskTestCases))
			tasks.GET("/:id/testcases/options", htmx.Only, Handler("api.v2.listTaskTestCasesOptions", s.ListTaskTestCasesOptions))
			tasks.GET("/:id/testcases/select", htmx.Only, Handler("api.v2.selectTaskTestCases", s.SelectTaskTestCases))

			tasks.GET("/:id/metrics", Handler("api.v2.listMetrics", s.ListMetrics))
			tasks.POST("/:id/metrics", Handler("api.v2.createMetric", s.CreateMetric))
			tasks.GET("/:id/metrics/system", Handler("api.v2.listAvailableSystemMetrics", s.AvailableSystemMetrics))
			tasks.POST("/:id/metrics/system", Handler("api.v2.addSystemMetric", s.AddSystemMetric))

			tasks.GET("/:id/generations", Handler("api.v2.listTaskGenerations", s.ListTaskGenerations))

			tasks.GET("/:id/usage", Handler("api.v2.listTaskUsage", s.RetrieveTaskUsage))
			tasks.GET("/:id/deployment", Handler("api.v2.retrieveTaskDeployment", s.RetrieveTaskDeployment))
			tasks.GET("/:id/versions", Handler("api.v2.listTaskVersions", s.ListTaskVersions))
			tasks.POST("/:id/versions", Handler("api.v2.createTaskVersion", s.CreateTaskVersion))
			tasks.GET("/:id/versions/options", htmx.Only, Handler("api.v2.listTaskVersionsOptions", s.ListTaskVersionsOptions))

			// NOTE: these routes do not have the taskID but the task version ID in the path.
			versions := tasks.Group("/versions")
			{
				versions.GET("/:id", Handler("api.v2.retrieveTaskVersion", s.RetrieveTaskVersion))
				versions.PUT("/:id", Handler("api.v2.updateTaskVersion", s.UpdateTaskVersion))
				versions.DELETE("/:id", Handler("api.v2.deleteTaskVersion", s.DeleteTaskVersion))
			}
		}

		testcases := v2a.Group("/testcases")
		{
			testcases.GET("", Handler("api.v2.listTestCases", s.ListTestCases))
			testcases.POST("", Handler("api.v2.createTestCase", s.CreateTestCase))
			testcases.GET("/:id", Handler("api.v2.retrieveTestCase", s.RetrieveTestCase(testcaseDetailTemplate)))
			testcases.GET("/:id/edit", Handler("api.v2.editTestCaseForm", s.RetrieveTestCase(testcaseEditTemplate)))
			testcases.GET("/:id/delete", Handler("api.v2.deleteTestCaseModal", s.RetrieveTestCase(testcaseDeleteTemplate)))
			testcases.PUT("/:id", Handler("api.v2.updateTestCase", s.UpdateTestCase))
			testcases.DELETE("/:id", Handler("api.v2.deleteTestCase", s.DeleteTestCase))
			testcases.POST("/:id/render", Handler("api.v2.promptRenderTestCase", s.PromptRenderTestCase))

			testcases.POST("/download", Handler("api.v2.downloadTestCases", s.DownloadTestCases))
			testcases.POST("/upload", Handler("api.v2.uploadTestCases", s.UploadTestCases))

			testcases.GET("/:id/versions/:version", Handler("api.v2.retrieveTestCaseVersion", s.RetrieveTestCaseVersion(testcaseVersionDetailTemplate)))
			testcases.GET("/:id/versions/:version/edit", Handler("api.v2.editTestCaseVersionForm", s.RetrieveTestCaseVersion(testcaseVersionEditTemplate)))
			testcases.POST("/:id/versions/:version/render", Handler("api.v2.promptRenderTestCaseVersion", s.PromptRenderTestCaseVersion))
			testcases.DELETE("/:id/versions/:version", Handler("api.v2.deleteTestCaseVersion", s.DeleteTestCaseVersion))
		}

		metrics := v2a.Group("/metrics")
		{
			metrics.GET("/:id", Handler("api.v2.retrieveMetric", s.RetrieveMetric(metricDetailTemplate)))
			metrics.GET("/:id/edit", Handler("api.v2.editMetricForm", s.RetrieveMetric(metricEditTemplate)))
			metrics.GET("/:id/delete", Handler("api.v2.deleteMetricModal", s.RetrieveMetric(metricDeleteTemplate)))
			metrics.PUT("/:id", Handler("api.v2.updateMetric", s.UpdateMetric))
			metrics.DELETE("/:id", Handler("api.v2.deleteMetric", s.DeleteMetric))
		}

		users := v2a.Group("/users")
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

	// Disabled APIv1 Routes.
	// TODO: remove these once v2 API is completely finished.
	v1oDisabled := s.router.Group("/v1")
	{
		// Status/Heartbeat endpoint
		v1oDisabled.GET("/status", s.disabledV1Handler)

		// Documentation routes
		v1oDisabled.GET("/docs/openapi.:ext", s.disabledV1Handler)
		v1oDisabled.GET("/docs", s.disabledV1Handler)

		// MCP integration OAuth redirect (browser; unauthenticated — validated via OAuth state server-side)
		// NOTE: Path should match [mcp.IntegrationOAuthCallbackPath].
		v1oDisabled.GET("/oauth/callback/mcp", s.disabledV1Handler)

		// Temporary signed download links for Media rows
		v1oDisabled.GET("/media/secure/:filename", s.disabledV1Handler)
	}
	v1aDisabled := s.router.Group("/v1", authenticate)
	{
		// Backup endpoint
		if s.conf.Backup.EnableAPI {
			v1aDisabled.GET("/backup", s.disabledV1Handler)
		}

		// Providers endpoint
		providers := v1aDisabled.Group("/providers")
		{
			providers.GET("/llms", s.disabledV1Handler)
		}

		// LLMs endpoint
		llms := v1aDisabled.Group("/llms")
		{
			llms.GET("", s.disabledV1Handler)
			llms.POST("", s.disabledV1Handler)
			llms.GET("/:id", s.disabledV1Handler)
			llms.PUT("/:id", s.disabledV1Handler)
			llms.DELETE("/:id", s.disabledV1Handler)
			llms.GET("/options", s.disabledV1Handler)
			llms.GET("/:id/preview", s.disabledV1Handler)
		}

		// Integrations endpoint
		integrations := v1aDisabled.Group("/integrations")
		{
			integrations.GET("", s.disabledV1Handler)
			integrations.POST("", s.disabledV1Handler)
			integrations.POST("/:id/oauth/begin", s.disabledV1Handler)
			integrations.POST("/:id/oauth/cancel", s.disabledV1Handler)
			integrations.GET("/:id/oauth/status", s.disabledV1Handler)
			integrations.GET("/:id", s.disabledV1Handler)
			integrations.PUT("/:id", s.disabledV1Handler)
			integrations.DELETE("/:id", s.disabledV1Handler)
			integrations.GET("/:id/refresh", s.disabledV1Handler)
			integrations.GET("/options", s.disabledV1Handler)
			integrations.GET("/card", s.disabledV1Handler)
		}

		// Agents endpoint
		agents := v1aDisabled.Group("/agents")
		{
			agents.GET("", s.disabledV1Handler)
			agents.POST("", s.disabledV1Handler)
			agents.GET("/:id", s.disabledV1Handler)
			agents.PUT("/:id", s.disabledV1Handler)
			agents.DELETE("/:id", s.disabledV1Handler)
			agents.GET("/:id/edit", s.disabledV1Handler)
			agents.GET("/:id/tasks", s.disabledV1Handler)
			agents.GET("/:id/tasks/experiments", s.disabledV1Handler)
			agents.GET("/:id/tasks/evaluations", s.disabledV1Handler)
			agents.GET("/:id/tasks/testcases", s.disabledV1Handler)
			agents.GET("/:id/tasks/options", s.disabledV1Handler)
			agents.POST("/:id/tasks", s.disabledV1Handler)
		}

		// Tasks endpoint
		tasks := v1aDisabled.Group("/tasks")
		{
			tasks.GET("/:id", s.disabledV1Handler)
			tasks.GET("/:id/edit", s.disabledV1Handler)
			tasks.PUT("/:id", s.disabledV1Handler)
			tasks.DELETE("/:id", s.disabledV1Handler)
			tasks.GET("/:id/experiments", s.disabledV1Handler)
			tasks.POST("/:id/experiments", s.disabledV1Handler)
			tasks.GET("/:id/experiments/options", s.disabledV1Handler)
			tasks.GET("/:id/testcases", s.disabledV1Handler)
			tasks.GET("/:id/testcases/preview", s.disabledV1Handler)
			tasks.POST("/:id/testcases", s.disabledV1Handler)
			tasks.GET("/:id/testcases/download", s.disabledV1Handler)
			tasks.POST("/:id/testcases/upload", s.disabledV1Handler)
			tasks.GET("/:id/runs", s.disabledV1Handler)
			tasks.GET("/:id/metrics", s.disabledV1Handler)
			tasks.POST("/:id/metrics", s.disabledV1Handler)
		}

		// Experiments endpoint
		experiments := v1aDisabled.Group("/experiments")
		{
			experiments.GET("/:id", s.disabledV1Handler)
			experiments.PUT("/:id", s.disabledV1Handler)
			experiments.PATCH("/:id", s.disabledV1Handler)
			experiments.DELETE("/:id", s.disabledV1Handler)
			experiments.POST("/:id/clone", s.disabledV1Handler)
			experiments.GET("/:id/edit", s.disabledV1Handler)
			experiments.GET("/:id/generations", s.disabledV1Handler)
			experiments.GET("/:id/scores", s.disabledV1Handler)

			reviews := experiments.Group("/:id/reviews")
			{
				reviews.GET("", s.disabledV1Handler)
			}

			comments := experiments.Group("/:id/comments", SetParam("ctype", "experiment"))
			{
				comments.GET("", s.disabledV1Handler)
				comments.POST("", s.disabledV1Handler)
				comments.PUT("/:commentID", s.disabledV1Handler)
				comments.DELETE("/:commentID", s.disabledV1Handler)
			}
		}

		// Media endpoint
		media := v1aDisabled.Group("/media")
		{
			media.GET("", s.disabledV1Handler)
			media.POST("", s.disabledV1Handler)
			media.GET("/:id", s.disabledV1Handler)
			media.PUT("/:id", s.disabledV1Handler)
			media.DELETE("/:id", s.disabledV1Handler)
		}

		// Metrics endpoint
		metrics := v1aDisabled.Group("/metrics")
		{
			metrics.GET("/:id", s.disabledV1Handler)
			metrics.PUT("/:id", s.disabledV1Handler)
			metrics.DELETE("/:id", s.disabledV1Handler)
		}

		// Generations endpoint
		generations := v1aDisabled.Group("/generations")
		{
			generations.GET("/:id", s.disabledV1Handler)
			generations.PUT("/:id", s.disabledV1Handler)
			generations.GET("/:id/metrics", s.disabledV1Handler)

			comments := generations.Group("/:id/comments", SetParam("ctype", "generation"))
			{
				comments.GET("", s.disabledV1Handler)
				comments.POST("", s.disabledV1Handler)
				comments.PUT("/:commentID", s.disabledV1Handler)
				comments.DELETE("/:commentID", s.disabledV1Handler)
			}
		}

		// Reviews endpoint
		reviews := v1aDisabled.Group("/reviews")
		{
			reviews.GET("", s.disabledV1Handler)
			reviews.POST("", s.disabledV1Handler)
			reviews.POST("/batch", s.disabledV1Handler)
			reviews.GET("/:id", s.disabledV1Handler)
			reviews.PUT("/:id", s.disabledV1Handler)
			reviews.DELETE("/:id", s.disabledV1Handler)
		}

		reviewers := v1aDisabled.Group("/reviewers")
		{
			reviewers.GET("", s.disabledV1Handler)
		}

		// Evaluations endpoint
		evaluations := v1aDisabled.Group("/evaluations")
		{
			evaluations.GET("", s.disabledV1Handler)
			evaluations.GET("/summary", s.disabledV1Handler)
			evaluations.GET("/compare", s.disabledV1Handler)
		}

		// Feedback endpoint
		feedback := v1aDisabled.Group("/feedback")
		{
			feedback.GET("", s.disabledV1Handler)
			feedback.POST("", s.disabledV1Handler)
			feedback.GET("/:id", s.disabledV1Handler)
			feedback.PUT("/:id", s.disabledV1Handler)
			feedback.DELETE("/:id", s.disabledV1Handler)
		}

		// Notifications endpoint
		notifications := v1aDisabled.Group("/notifications")
		{
			notifications.GET("", s.disabledV1Handler)
			notifications.POST("", s.disabledV1Handler)
			notifications.GET("/:id", s.disabledV1Handler)
			notifications.PUT("/:id", s.disabledV1Handler)
			notifications.PATCH("/:id/read", s.disabledV1Handler)
			notifications.DELETE("/:id", s.disabledV1Handler)
		}

		// Dashboard summaries
		dashboardSummary := v1aDisabled.Group("/dashboard-summary")
		{
			dashboardSummary.GET("/main", s.disabledV1Handler)
		}
	}

	return nil
}

// Disables v1 API routes via returning a 503 Service Unavailable error.
// TODO: remove this once v1 API is completely eliminated.
func (s *Server) disabledV1Handler(c *gin.Context) {
	c.JSON(http.StatusServiceUnavailable, api.Reply{Success: false, Error: "v1 API is disabled"})
}

// ############################################################################
// Private Routes API
// ############################################################################

// addNoCacheHeaders sets cache headers on studio HTML routes so the browser does not restore them from
// the back-forward cache (bfcache) without a new GET, which would skip session re-binding.
func addNoCacheHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == http.MethodGet {
			c.Header("Cache-Control", "no-store, no-cache")
			c.Header("Pragma", "no-cache")
		}
		c.Next()
	}
}

// taskRoutes registers the wildcard API route and loads task routes from disk.
func (s *Server) taskRoutes() (err error) {
	if !s.conf.Tasks.EnableLoader {
		return nil
	}
	horizonAPI := s.router.Group("/api", s.authenticate)
	horizonAPI.POST("/*horizonPath", s.dispatchTaskRoute)
	return s.reloadTaskRoutes()
}

// reloadTaskRoutes rebuilds and atomically swaps the Horizon task route dispatch map.
func (s *Server) reloadTaskRoutes() (err error) {
	rlog.DebugAttrs(context.Background(), "task routes reload: starting")

	// Attempt to load the task routes from the disk-based archive.
	var loader *archive.File
	if loader, err = archive.Open(s.conf.Tasks.LoaderPath, archive.ModeRead); err != nil {
		return err
	}
	defer loader.Close()

	// Extract the set of Horizon handlers from the archive.
	var handlers []horizon.Handler
	if handlers, err = horizon.Handlers(loader); err != nil {
		return err
	}

	// Build a dispatch map of normalized routes to their corresponding handlers.
	routes := make(map[string]horizon.Handler)
	for _, handler := range handlers {
		for route := range handler.Routes() {
			routes[normalizeTaskRoute(route)] = handler
		}
	}

	// Atomically update the server's task route dispatch map.
	s.taskRoutesMu.Lock()
	defer s.taskRoutesMu.Unlock()
	s.taskRouteDispatch = routes

	rlog.DebugAttrs(context.Background(), "task routes reloaded", slog.String("tasks.zip_path", s.conf.Tasks.LoaderPath))
	return nil
}

// dispatchTaskRoute dispatches wildcard /api task requests to the current Horizon handler.
func (s *Server) dispatchTaskRoute(c *gin.Context) {
	// Normalize the task route path.
	path := normalizeTaskRoute(c.Param("horizonPath"))

	// Read the handler for the normalized route.
	s.taskRoutesMu.RLock()
	handler, ok := s.taskRouteDispatch[path]
	s.taskRoutesMu.RUnlock()

	// Return a 404 if the handler is not found.
	if !ok {
		rlog.ErrorAttrs(context.Background(), "task route not found", slog.String("path", path))
		c.JSON(http.StatusNotFound, api.Reply{Success: false, Error: "task route not found"})
		return
	}

	// Dispatch the request to the handler.
	handler.Handle(c)
}

// normalizeTaskRoute normalizes Horizon task routes for dispatch map lookups.
func normalizeTaskRoute(path string) string {
	return strings.Trim(strings.TrimSpace(path), "/")
}
