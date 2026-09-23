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
	"go.rtnl.ai/endeavor/pkg/docs"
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

	// Instantiate authentication middleware. CSRF protection is applied only
	// after authentication. The bootstrap middleware issues tokens when the
	// browser has none; Gimlet skips validation for safe methods.
	var authenticate gin.HandlerFunc
	if authenticate, err = auth.Authenticate(s.auth); err != nil {
		return err
	}
	s.authHandlers = append(s.authHandlers, authenticate)
	s.authHandlers = append(s.authHandlers, s.csrfBootstrap())
	s.authHandlers = append(s.authHandlers, csrfProtection(s.csrf))

	// NotFound and NotAllowed routes
	s.router.NoRoute(s.NotFound)
	s.router.NoMethod(s.NotAllowed)

	// Error routes
	s.router.GET("/not-found", s.NotFound)
	s.router.GET("/not-allowed", s.NotAllowed)
	s.router.GET("/error", s.InternalError)
	s.router.GET("/csrf", s.CSRFToken)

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

		// OAuth popup holding page (no secrets; shown while begin runs)
		uio.GET("/oauth/connecting", s.OAuthConnectingPage)
	}

	// Web UI routes (authenticated)
	ui := s.router.Group("", s.authHandlers...)
	{
		ui.GET("/", s.Dashboard)
		ui.GET("/team", s.TeamPage)
		ui.GET("/settings", s.WorkspaceSettingsPage)
		ui.GET("/governance", s.GovernancePage)
		ui.GET("/media", s.MediaPage)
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
			tools.GET("/:id/status", htmx.Only, Handler("ui.integrationStatus", s.IntegrationStatus))
			tools.POST("/:id/oauth/reauthorize", htmx.Only, Handler("ui.oauthReauthorize", s.OAuthReauthorize))
		}

		compass := ui.Group("/compass")
		{
			compass.GET("/", Handler("ui.compassIndexPage", s.CompassIndexPage))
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
				evaluations.GET("", Handler("ui.evaluationsPage", s.EvaluationsPage))
			}

			generations := studio.Group("/generations")
			{
				generations.GET("", s.GenerationsPage)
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

		// Documentation pages are static UI content and are available to authenticated users.
		docs.Routes(ui.Group("/docs"))

		// Admin pages are used for debugging and application management.
		ui.GET("/radish", s.RadishDashboardPage)
	}

	// Unauthenticated API Routes
	// it was converted from v1 by copying the v1 routes and replacing "v1" with
	// "v2".
	//
	// NOTE: When adding an unauthenticated route, also add its path to the public
	// map in TestV2Auth in pkg/server/common_test.go.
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

		// OAuth callback (browser; unauthenticated — validated via OAuth state server-side)
		v2o.GET(strings.TrimPrefix(mcp.OAuthCallbackPath, "/v2"), s.OAuthCallback)

		// Temporary signed download links for Media rows
		v2o.GET("/media/secure", Handler("api.v2.serveSecureMedia", ServeSecureMedia))
		v2o.GET("/media/secure/:filename", Handler("api.v2.serveSecureMedia", ServeSecureMedia))
	}

	// Authenticated APIv2 Routes.
	v2a := s.router.Group("/v2", s.authHandlers...)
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
			compass.POST("/experiments/tokens", Handler("api.v2.estimateCompassExperimentTokens", s.EstimateCompassExperimentTokens))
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
			agents.GET("/:id/tasks", Handler("api.v2.listTasks", s.ListTasks(tasksListTemplate)))
			agents.GET("/:id/tasks/testcase", htmx.Only, Handler("api.v2.testcaseFromGenerationModal", s.ListTasks(generationsTasksTemplate)))
			agents.POST("/:id/tasks", Handler("api.v2.createTask", s.CreateTask))
			agents.GET("/:id/testcases", Handler("api.v2.listAgentTestCases", s.ListAgentTestCases))
		}

		environments := v2a.Group("/environments")
		{
			environments.GET("", Handler("api.v2.listEnvironments", s.ListEnvironments))
			environments.POST("", Handler("api.v2.createEnvironment", s.CreateEnvironment))
			environments.GET("/:id", Handler("api.v2.retrieveEnvironment", s.RetrieveEnvironment))
			environments.PUT("/:id", Handler("api.v2.updateEnvironment", s.UpdateEnvironment))
			environments.PATCH("/:id", Handler("api.v2.patchEnvironment", s.PatchEnvironment))
			environments.DELETE("/:id", Handler("api.v2.deleteEnvironment", s.DeleteEnvironment))
		}

		// TODO: add list generations endpoint for the experiment
		experiments := v2a.Group("/experiments")
		{
			experiments.POST("/horizon/export", Handler("api.v2.exportExperiments", s.ExportExperiments))
			experiments.POST("/horizon/export/:filename", Handler("api.v2.exportExperiments", s.ExportExperiments))
			experiments.GET("/horizon/export", htmx.Only, Handler("ui.v2.listExperimentHorizonOptions", s.ListExperimentHorizonOptions))
			experiments.GET("/:id/tokens", Handler("api.v2.tokenCount", s.ExperimentTokenCount))
			experiments.GET("/:id", Handler("api.v2.retrieveExperiment", s.RetrieveExperiment(experimentDetailTemplate)))
			experiments.GET("/:id/status", htmx.Only, Handler("api.v2.experimentStatus", s.ExperimentStatus))
			experiments.GET("/:id/reviews", Handler("api.v2.listExperimentReviews", s.ListExperimentReviews))
			experiments.PUT("/:id", Handler("api.v2.updateExperiment", s.UpdateExperiment))
			experiments.PATCH("/:id", Handler("api.v2.patchExperiment", s.UpdateExperiment))
			experiments.PUT("/:id/capabilities", Handler("api.v2.updateExperimentCapabilities", s.UpdateExperimentCapabilities))
			experiments.DELETE("/:id", Handler("api.v2.deleteExperiment", s.DeleteExperiment))
			experiments.GET("/:id/edit", Handler("api.v2.editExperimentForm", s.RetrieveExperiment(experimentEditTemplate)))
			experiments.GET("/:id/delete", Handler("api.v2.deleteExperimentModal", s.RetrieveExperiment(experimentDeleteTemplate)))
			experiments.GET("/:id/clone", Handler("api.v2.cloneExperiment", s.CloneExperiment))
			experiments.GET("/:id/scores", Handler("api.v2.listExperimentScores", s.ExperimentScores))
			experiments.GET("/:id/testcases", Handler("api.v2.listExperimentTestCases", s.ListExperimentTestCases))
			experiments.POST("/:id/testcases", Handler("api.v2.updateExperimentTestCases", s.UpdateExperimentTestCases))
			experiments.GET("/:id/parameters", Handler("api.v2.retrieveModelParameters", s.RetrieveModelParameters))

			comments := experiments.Group("/:id/comments")
			{
				comments.GET("", Handler("api.v2.listExperimentComments", s.ListExperimentComments))
				comments.POST("", Handler("api.v2.createExperimentComment", s.CreateExperimentComment))
				comments.PUT("/:commentID", Handler("api.v2.updateExperimentComment", s.UpdateExperimentComment))
				comments.DELETE("/:commentID", Handler("api.v2.deleteExperimentComment", s.DeleteExperimentComment))
			}
		}

		reviews := v2a.Group("/reviews")
		{
			reviews.POST("/batch", Handler("api.v2.inviteReviewers", s.InviteReviewers))
			reviews.GET("/:id/delete", htmx.Only, Handler("api.v2.deleteReviewModal", s.DeleteReviewModal))
			reviews.DELETE("/:id", Handler("api.v2.deleteReview", s.DeleteReview))
		}

		reviewers := v2a.Group("/reviewers", htmx.Only)
		{
			reviewers.GET("", Handler("api.v2.listReviewers", s.ListReviewers))
		}

		// Evaluations provides comparision utilities for experiments on task for the UI only.
		evaluations := v2a.Group("/evaluations", htmx.Only)
		{
			evaluations.GET("", Handler("api.v2.listEvaluations", s.ListEvaluations))
			evaluations.GET("/summary", Handler("api.v2.listEvaluationsSummary", s.ListEvaluationsSummary))
			evaluations.GET("/compare", Handler("api.v2.compareEvaluations", s.CompareEvaluations))
		}

		generations := v2a.Group("/generations")
		{
			generations.GET("", Handler("api.v2.listGenerations", s.ListGenerations))
			generations.GET("/:id", Handler("api.v2.retrieveGeneration", s.RetrieveGeneration))
			generations.GET("/:id/delete", htmx.Only, Handler("api.v2.deleteGenerationModal", s.DeleteGenerationModal))
			generations.GET("/:id/metrics", Handler("api.v2.listGenerationMetrics", s.ListGenerationMetrics))
			generations.POST("/:id/feedback", Handler("api.v2.submitGenerationFeedback", s.SubmitGenerationFeedback))
			generations.DELETE("/:id", Handler("api.v2.deleteGeneration", s.DeleteGeneration))
			generations.POST("/:id/testcase", Handler("api.v2.testCaseFromGeneration", s.TestCaseFromGeneration))
			generations.POST("/:id/golden", Handler("api.v2.setGoldenExamples", s.SetGoldenExamples))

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

		releases := v2a.Group("/releases")
		{
			releases.GET("", Handler("api.v2.listReleases", s.ListReleases))
			releases.POST("", Handler("api.v2.createRelease", s.CreateRelease))
			releases.POST("/horizon/export", Handler("api.v2.exportReleases", s.ExportReleases))
			releases.POST("/horizon/export/:filename", Handler("api.v2.exportReleases", s.ExportReleases))
			releases.GET("/horizon/export", htmx.Only, Handler("ui.v2.listReleaseHorizonOptions", s.ListReleaseHorizonOptions))
			releases.GET("/:id/delete", htmx.Only, Handler("api.v2.deleteReleaseModal", s.RetrieveRelease(taskDeleteTemplate)))
			releases.GET("/:id/test", htmx.Only, Handler("api.v2.testReleaseModal", s.RetrieveRelease(testReleaseTemplate)))
			releases.POST("/:id/test", Handler("api.v2.testRelease", s.TestRelease(testReleaseOutput)))
			releases.GET("/:id", Handler("api.v2.retrieveRelease", s.RetrieveRelease(releaseDetailTemplate)))
			releases.PUT("/:id", Handler("api.v2.updateRelease", s.UpdateRelease))
			releases.PATCH("/:id", Handler("api.v2.patchRelease", s.PatchRelease))
			releases.DELETE("/:id", Handler("api.v2.deleteRelease", s.DeleteRelease))
			releases.GET("/:id/generations", Handler("api.v2.listReleaseGenerations", s.ListReleaseGenerations))
			releases.POST("/:id/clone", Handler("api.v2.cloneRelease", s.CloneRelease))
			releases.POST("/:id/deploy", Handler("api.v2.deployRelease", s.DeployRelease))
			releases.POST("/:id/retire", Handler("api.v2.retireRelease", s.RetireRelease))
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
			models.GET("/:id/environments", htmx.Only, Handler("api.v2.listModelEnvironments", s.ListModelEnvironments))
			models.GET("/:id/usage", Handler("api.v2.retrieveModelUsage", s.RetrieveModelUsage))
		}
		media := v2a.Group("/media")
		{
			media.GET("", Handler("api.v2.listMedia", s.ListMedia(mediaListTemplate)))
			media.GET("/testcases", htmx.Only, Handler("api.v2.listMediaTestCases", s.ListMedia(mediaTestCasesTemplate)))
			media.POST("", Handler("api.v2.createMedia", s.CreateMedia))
			media.GET("/search", Handler("api.v2.searchMedia", s.SearchMedia))
			media.GET("/:id/thumbnail", htmx.Only, Handler("api.v2.retrieveMediaThumbnail", s.RetrieveMediaThumbnail(mediaThumbnailTemplate)))
			media.GET("/:id/edit", Handler("api.v2.editMedia", s.RetrieveMedia(mediaEditTemplate, false)))
			media.GET("/:id/delete", Handler("api.v2.deleteMediaModal", s.RetrieveMedia(mediaDeleteTemplate, true)))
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
			providers.GET("/:id/status", htmx.Only, Handler("api.v2.providerStatus", s.ProviderStatus))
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
			integrations.GET("/:id", Handler("api.v2.retrieveIntegration", s.RetrieveIntegration(integrationDetailTemplate)))
			integrations.GET("/:id/edit", htmx.Only, Handler("api.v2.editIntegration", s.RetrieveIntegration(integrationEditTemplate)))
			integrations.GET("/:id/oauth/edit", htmx.Only, Handler("api.v2.editIntegrationOAuth", s.RetrieveIntegration(integrationOAuthTemplate)))
			integrations.GET("/:id/delete", htmx.Only, Handler("api.v2.deleteIntegrationModal", s.RetrieveIntegration(integrationDeleteTemplate)))
			integrations.PUT("/:id", Handler("api.v2.updateIntegration", s.UpdateOrPatchIntegration))
			integrations.PATCH("/:id", Handler("api.v2.patchIntegration", s.UpdateOrPatchIntegration))
			integrations.DELETE("/:id", Handler("api.v2.deleteIntegration", s.DeleteIntegration))
			integrations.GET("/:id/refresh", Handler("api.v2.refreshIntegration", s.RefreshIntegration))

		}

		oauth := v2a.Group("/oauth")
		{
			oauth.POST("/begin", Handler("api.v2.oauthBegin", s.OAuthBegin))
			oauth.POST("/cancel", Handler("api.v2.oauthCancel", s.OAuthCancel))
			oauth.GET("/status", Handler("api.v2.oauthStatus", s.OAuthStatus))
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

			tasks.GET("/:id/experiments", Handler("api.v2.listExperiments", s.ListExperiments(experimentsListTemplate)))
			tasks.POST("/:id/experiments", Handler("api.v2.createExperiment", s.CreateExperiment))
			tasks.GET("/:id/experiments/options", htmx.Only, Handler("api.v2.listTaskExperimentsOptions", s.ListExperiments(experimentsOptionsTemplate)))

			tasks.GET("/:id/testcases", Handler("api.v2.listTaskTestCases", s.ListTaskTestCases))
			tasks.GET("/:id/testcases/options", htmx.Only, Handler("api.v2.listTaskTestCasesOptions", s.ListTaskTestCasesOptions))
			tasks.GET("/:id/testcases/select", htmx.Only, Handler("api.v2.selectTaskTestCases", s.SelectTaskTestCases))

			tasks.GET("/:id/metrics", Handler("api.v2.listMetrics", s.ListMetrics))
			tasks.POST("/:id/metrics", Handler("api.v2.createMetric", s.CreateMetric))
			tasks.GET("/:id/metrics/system", Handler("api.v2.listAvailableSystemMetrics", s.AvailableSystemMetrics))
			tasks.POST("/:id/metrics/system", Handler("api.v2.addSystemMetric", s.AddSystemMetric))

			tasks.GET("/:id/usage", Handler("api.v2.listTaskUsage", s.RetrieveTaskUsage))
			tasks.GET("/:id/deployment", Handler("api.v2.retrieveTaskDeployment", s.RetrieveTaskDeployment))
			tasks.GET("/:id/releases", Handler("api.v2.listTaskReleases", s.ListTaskReleases))
			tasks.POST("/:id/releases", Handler("api.v2.createTaskRelease", s.CreateTaskRelease))
			tasks.GET("/:id/releases/options", htmx.Only, Handler("api.v2.listTaskReleasesOptions", s.ListTaskReleasesOptions))
		}

		testcases := v2a.Group("/testcases")
		{
			testcases.GET("", Handler("api.v2.listTestCases", s.ListTestCases(testcasesListTemplate)))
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

			testcases.GET("/golden", htmx.Only, Handler("api.v2.listGoldenTestCases", s.ListTestCases(testcasesGoldenTemplate)))
			testcases.PUT("/:id/golden", Handler("api.v2.updateGoldenExample", s.UpdateGoldenExample))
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

		radish := v2a.Group("/radish")
		{
			radish.GET("/info", Handler("api.v2.radishInfo", s.RadishInfo))
			radish.GET("/series", Handler("api.v2.radishTimeSeries", s.RadishTimeSeries))
			radish.GET("/tasks", Handler("api.v2.radishListTasks", s.RadishList))
			radish.GET("/tasks/:id", Handler("api.v2.radishDetail", s.RadishDetail))
		}
	}

	// TODO: remove this once we no longer need v1
	// Keep a compact compatibility response for stale v1 clients and templates.
	s.router.Any("/v1", s.disabledV1Handler)
	s.router.Any("/v1/*path", s.disabledV1Handler)

	return nil
}

// TODO: remove this once we no longer need v1
// Disables v1 API routes via returning a 503 Service Unavailable error.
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

// registerHorizonRoutes registers the wildcard API routes and loads Compass
// task routes from disk if the horizon loader is enabled.
func (s *Server) registerHorizonRoutes() (err error) {
	// Always register the routes so the default release executor is available
	// even when the horizon loader is disabled.
	horizonAPI := s.router.Group("/api", s.authHandlers...)
	{
		// Use the body to load context.
		horizonAPI.POST("/*horizonPath", s.dispatchHorizonRoute)
		// Use the "context" query param to load context.
		horizonAPI.GET("/*horizonPath", Handler("api.v2.executeRelease", s.ExecuteRelease))
	}

	if !s.conf.Tasks.EnableLoader {
		return nil
	}
	return s.reloadHorizonLoaderRoutes()
}

// reloadHorizonLoaderRoutes rebuilds and atomically swaps the Horizon task route
// dispatch map.
func (s *Server) reloadHorizonLoaderRoutes() (err error) {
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
			routes[normalizeHorizonRoute(route)] = handler
		}
	}

	// Atomically update the server's task route dispatch map.
	s.taskRoutesMu.Lock()
	defer s.taskRoutesMu.Unlock()
	s.taskRouteDispatch = routes

	rlog.DebugAttrs(context.Background(), "task routes reloaded", slog.String("tasks.zip_path", s.conf.Tasks.LoaderPath))
	return nil
}

// dispatchHorizonRoute dispatches wildcard /api task requests to the correct
// handler, either the horizon loader handler or the default release executor.
func (s *Server) dispatchHorizonRoute(c *gin.Context) {
	// Normalize the task route path.
	path := normalizeHorizonRoute(c.Param("horizonPath"))

	// Read the handler for the normalized route.
	s.taskRoutesMu.RLock()
	handler, ok := s.taskRouteDispatch[path]
	s.taskRoutesMu.RUnlock()

	// If it's not a compass route, it might be a deployed release.
	if !ok {
		/* TODO: Unify Compass task execution with the Gyro engine. Until then,
		piggyback on this dispatcher for persisted release execution when no
		Compass task route claims the path. This does mean that compass routes
		will override any similar routes for releases, but that is unavoidable
		for now due to how gin routers work with the wildcard routes. */
		if herr := s.ExecuteRelease(c.Request.Context(), c); herr != nil {
			c.Error(herr)
			c.JSON(herr.Status, herr.Reply)
		}
		return
	}

	// Dispatch the request to the handler.
	handler.Handle(c)
}

// normalizeHorizonRoute normalizes Horizon task routes for dispatch map lookups.
func normalizeHorizonRoute(path string) string {
	return strings.Trim(strings.TrimSpace(path), "/")
}
