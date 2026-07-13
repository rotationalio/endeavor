package server

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg"
	api "go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/docs"
	"go.rtnl.ai/endeavor/pkg/horizon/archive"
	horizon "go.rtnl.ai/endeavor/pkg/horizon/handler"
	mediaserve "go.rtnl.ai/endeavor/pkg/media/serve"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	"go.rtnl.ai/endeavor/pkg/web"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/auth"
	"go.rtnl.ai/gimlet/logger"
	"go.rtnl.ai/gimlet/secure"
	"go.rtnl.ai/x/rlog"
)

// Sets up the server's middleware and routes.
func (s *Server) setupRoutes() (err error) {
	// Setup HTML template renderer.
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
		ui.GET("/registry", s.LLMRegistryPage)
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

		llms := ui.Group("/llms")
		{
			llms.GET("/:id", s.LLMDetailPage)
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
				experiments.GET("", s.ExperimentsPage)
				experiments.GET("/create", s.ExperimentsCreate)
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

			studio.GET("/test-cases", s.TestCasesPage)
			studio.GET("/workflows", s.WorkflowsPage)
			studio.GET("/environments", s.EnvironmentsPage)
		}

		// Add documentation routes
		docs.Routes(ui.Group("/docs"))
	}

	// Unauthenticated API Routes
	v1o := s.router.Group("/v1")
	{
		// Status/Heartbeat endpoint
		v1o.GET("/status", s.Status)

		// Documentation routes
		v1o.GET("/docs/openapi.:ext", s.OpenAPI())
		v1o.GET("/docs", s.APIDocs)

		// Authentication proxy endpoint
		v1o.Any("/authenticate", s.QuarterdeckProxy())
		v1o.Any("/reauthenticate", s.QuarterdeckProxy())

		// Forgot/Reset password proxy endpoint
		v1o.Any("/forgot-password", s.QuarterdeckProxy())
		v1o.Any("/reset-password", s.QuarterdeckProxy())

		// MCP integration OAuth redirect (browser; unauthenticated — validated via OAuth state server-side)
		// NOTE: Path should match [mcp.IntegrationOAuthCallbackPath].
		v1o.GET("/oauth/callback/mcp", s.MCPIntegrationOAuthCallback)

		// Temporary signed download links for Media rows
		v1o.GET("/media/secure/:filename", mediaserve.Handler(tracer))
	}

	// Authenticated API Routes (Including Content Negotiated Partials)
	v1 := s.router.Group("/v1", authenticate)
	{
		// Backup endpoint
		if s.conf.Backup.EnableAPI {
			v1.GET("/backup", s.DownloadBackup)
		}

		// Providers endpoint
		providers := v1.Group("/providers")
		{
			providers.GET("/llms", s.ProviderLLM)
		}

		// LLMs endpoint
		llms := v1.Group("/llms")
		{
			llms.GET("", s.ListLLMs)
			llms.POST("", s.CreateLLM)
			llms.GET("/:id", s.RetrieveLLM)
			llms.PUT("/:id", s.UpdateLLM)
			llms.DELETE("/:id", s.DeleteLLM)
			llms.GET("/options", s.ListLLMOptions)
			llms.GET("/:id/preview", s.PreviewLLM)
		}

		users := v1.Group("/users")
		{
			users.GET("", s.ListUsersV1)
			users.POST("", s.QuarterdeckProxy())
			users.GET("/:id", s.QuarterdeckProxy())
			users.PUT("/:id", s.QuarterdeckProxy())
			users.DELETE("/:id", s.QuarterdeckProxy())
			users.POST("/:id/password", s.QuarterdeckProxy())

			// Webhooks for Quarterdeck to sync users
			users.POST("/sync", s.SyncUpdateOrCreateUserV1)
			users.DELETE("/sync/:id", s.SyncDeleteUserV1)
		}

		// Integrations endpoint
		integrations := v1.Group("/integrations")
		{
			integrations.GET("", s.ListIntegrations)
			integrations.POST("", s.CreateIntegration)
			integrations.POST("/:id/oauth/begin", s.PostIntegrationOAuthBegin)
			integrations.POST("/:id/oauth/cancel", s.PostIntegrationOAuthCancel)
			integrations.GET("/:id/oauth/status", s.GetIntegrationOAuthStatus)
			integrations.GET("/:id", s.RetrieveIntegration)
			integrations.PUT("/:id", s.UpdateIntegration)
			integrations.DELETE("/:id", s.DeleteIntegration)
			integrations.GET("/:id/refresh", s.RefreshIntegration)
			integrations.GET("/options", s.ListIntegrationOptions)
			integrations.GET("/card", s.IntegrationCard)
		}

		// Agents endpoint
		agents := v1.Group("/agents")
		{
			agents.GET("", s.ListAgentsV1)
			agents.POST("", s.CreateAgentV1)
			agents.GET("/:id", s.RetrieveAgentV1)
			agents.PUT("/:id", s.UpdateAgentV1)
			agents.DELETE("/:id", s.DeleteAgentV1)
			agents.GET("/:id/edit", s.EditAgentV1)
			agents.GET("/:id/tasks", s.ListTasksV1)
			agents.GET("/:id/tasks/experiments", s.ListExperimentsByTask)
			agents.GET("/:id/tasks/evaluations", s.ListEvaluationsByTask)
			agents.GET("/:id/tasks/testcases", s.ListTestCasesByTask)
			agents.GET("/:id/tasks/options", s.ListTaskOptions)
			agents.POST("/:id/tasks", s.CreateTaskV1)
		}

		// Tasks endpoint
		// TODO: review these routes and determine which endpoints are still needed.
		tasks := v1.Group("/tasks")
		{
			tasks.GET("/:id", s.RetrieveTaskV1)
			tasks.GET("/:id/edit", s.EditTask)
			tasks.PUT("/:id", s.UpdateTaskV1)
			tasks.DELETE("/:id", s.DeleteTaskV1)
			tasks.GET("/:id/experiments", s.ListExperimentsV1)
			tasks.POST("/:id/experiments", s.CreateExperimentV1)
			tasks.GET("/:id/experiments/options", s.ListExperimentOptionsV1)
			tasks.GET("/:id/testcases", s.ListTestCases)
			tasks.GET("/:id/testcases/preview", s.PreviewTestCases)
			tasks.POST("/:id/testcases", s.CreateTestCase)
			tasks.GET("/:id/testcases/download", s.DownloadTestCases)
			tasks.POST("/:id/testcases/upload", s.UploadTestCases)
			tasks.GET("/:id/runs", s.ListRuns)
			tasks.GET("/:id/metrics", s.ListMetrics)
			tasks.POST("/:id/metrics", s.CreateMetric)
		}
		// TODO: review the above routes and determine which endpoints are still needed.

		// Experiments endpoint
		experiments := v1.Group("/experiments")
		{
			experiments.GET("/:id", s.RetrieveExperimentV1)
			experiments.PUT("/:id", s.UpdateExperimentV1)
			experiments.PATCH("/:id", s.UpdateExperimentV1)
			experiments.DELETE("/:id", s.DeleteExperimentV1)
			experiments.POST("/:id/clone", s.CloneExperimentV1)
			experiments.GET("/:id/edit", s.EditExperimentV1)
			experiments.GET("/:id/generations", s.ListGenerationsV1)
			experiments.GET("/:id/scores", s.ExperimentScoresV1)

			reviews := experiments.Group("/:id/reviews")
			{
				reviews.GET("", s.ListExperimentReviews)
			}

			comments := experiments.Group("/:id/comments", SetParam("ctype", "experiment"))
			{
				comments.GET("", s.ListComments)
				comments.POST("", s.CreateComment)
				comments.PUT("/:commentID", s.UpdateComment)
				comments.DELETE("/:commentID", s.DeleteComment)
			}
		}

		// Test cases endpoint
		testCases := v1.Group("/testcases")
		{
			testCases.GET("/:id", s.RetrieveTestCase)
			testCases.PUT("/:id", s.UpdateTestCase)
			testCases.DELETE("/:id", s.DeleteTestCase)
			testCases.GET("/:id/edit", s.EditTestCase)
			testCases.POST("/prompt", s.PreviewTestCase)
		}

		// Media endpoint
		media := v1.Group("/media")
		{
			media.GET("", s.ListMediaV1)
			media.POST("", s.CreateMediaV1)
			media.GET("/:id", s.RetrieveMediaV1)
			media.PUT("/:id", s.UpdateMediaV1)
			media.DELETE("/:id", s.DeleteMediaV1)
		}

		// Metrics endpoint
		metrics := v1.Group("/metrics")
		{
			metrics.GET("/:id", s.RetrieveMetric)
			metrics.PUT("/:id", s.UpdateMetric)
			metrics.DELETE("/:id", s.DeleteMetric)
		}

		// Generations endpoint
		generations := v1.Group("/generations")
		{
			generations.GET("/:id", s.RetrieveGenerationV1)
			generations.PUT("/:id", s.UpdateGenerationV1)
			generations.GET("/:id/metrics", s.GenerationMetricsV1)

			comments := generations.Group("/:id/comments", SetParam("ctype", "generation"))
			{
				comments.GET("", s.ListComments)
				comments.POST("", s.CreateComment)
				comments.PUT("/:commentID", s.UpdateComment)
				comments.DELETE("/:commentID", s.DeleteComment)
			}
		}

		// Reviews endpoint
		reviews := v1.Group("/reviews")
		{
			reviews.GET("", s.ListReviews)
			reviews.POST("", s.CreateReview)
			reviews.POST("/batch", s.InviteReviewers)
			reviews.GET("/:id", s.RetrieveReview)
			reviews.PUT("/:id", s.UpdateReview)
			reviews.DELETE("/:id", s.DeleteReview)
		}

		reviewers := v1.Group("/reviewers")
		{
			reviewers.GET("", s.ListReviewersV1)
		}

		// Evaluations endpoint
		evaluations := v1.Group("/evaluations")
		{
			evaluations.GET("", s.ListEvaluations)
			evaluations.GET("/summary", s.ListEvaluationsSummary)
			evaluations.GET("/compare", s.CompareEvaluations)
		}

		// Feedback endpoint
		feedback := v1.Group("/feedback")
		{
			feedback.GET("", s.ListFeedback)
			feedback.POST("", s.CreateFeedback)
			feedback.GET("/:id", s.RetrieveFeedback)
			feedback.PUT("/:id", s.UpdateFeedback)
			feedback.DELETE("/:id", s.DeleteFeedback)
		}

		// Notifications endpoint
		notifications := v1.Group("/notifications")
		{
			notifications.GET("", s.ListNotificationsV1)
			notifications.POST("", s.CreateNotificationV1)
			notifications.GET("/:id", s.RetrieveNotificationV1)
			notifications.PUT("/:id", s.UpdateNotificationV1)
			notifications.PATCH("/:id/read", s.UpdateNotificationReadV1)
			notifications.DELETE("/:id", s.DeleteNotificationV1)
		}

		// Compass endpoint
		compass := v1.Group("/compass")
		{
			compass.POST("/domain", s.GenerateDomain)
			compass.DELETE("/context", s.DeleteContext)
			compass.POST("/preview-agent", s.GenerateAgentPreview)
			compass.POST("/tasks", s.GenerateTasksAndMetrics)
			compass.POST("/agents/:id/tasks", s.CreateCompassAgentTasks)
			compass.DELETE("/tasks", s.DeleteCompassAgentTask)
			compass.DELETE("/metrics", s.DeleteCompassAgentMetric)
			compass.POST("/testcases", s.GenerateTestCases)
			compass.POST("/testcases/batch", s.CreateCompassTestCases)
			compass.DELETE("/testcases", s.DeleteCompassTestCases)
			compass.POST("/experiments", s.GenerateExperiments)
			compass.POST("/experiments/batch", s.CreateCompassExperiments)
			compass.GET("/llms/options", s.ListLLMOptionsForCompass)
		}

		// Dashboard summaries
		dashboardSummary := v1.Group("/dashboard-summary")
		{
			dashboardSummary.GET("/main", s.RetrieveMainDashboardSummary)
		}
	}

	// JSON-only APIv2 Routes.
	// TODO: when v2 is completed, replace the v1 routes with v2 routes and delete this.
	s.setupV2Routes(authenticate)

	return nil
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
		c.JSON(http.StatusNotFound, api.Error("task route not found"))
		return
	}

	// Dispatch the request to the handler.
	handler.Handle(c)
}

// normalizeTaskRoute normalizes Horizon task routes for dispatch map lookups.
func normalizeTaskRoute(path string) string {
	return strings.Trim(strings.TrimSpace(path), "/")
}
