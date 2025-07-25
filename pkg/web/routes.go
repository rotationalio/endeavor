package web

import (
	"io/fs"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/rotationalio/endeavor/pkg/logger"
)

// Sets up the server's middleware and routes.
func (s *Server) setupRoutes() (err error) {
	// Setup HTML template renderer.
	templateFiles, _ := fs.Sub(content, "templates")
	if s.router.HTMLRender, err = NewRender(templateFiles); err != nil {
		return err
	}

	// Create CORS configuration
	corsConf := cors.Config{
		AllowMethods:     []string{"GET", "HEAD"},
		AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization", "X-CSRF-TOKEN"},
		AllowOrigins:     []string{s.conf.Web.Origin},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}

	// Application Middleware
	// NOTE: ordering is important to how middleware is handled
	middlewares := []gin.HandlerFunc{
		logger.GinLogger("web"),

		// Panic recovery middleware
		gin.Recovery(),

		// CORS configuration allows the front-end to make cross-origin requests
		cors.New(corsConf),

		// Enabled API middleware
		s.APIEnabled(),

		// Enabled UI middleware
		s.UIEnabled(),
	}

	// Add the middleware to the router
	for _, middleware := range middlewares {
		if middleware != nil {
			s.router.Use(middleware)
		}
	}

	// TODO: Add error routes

	// Static Files
	staticFiles, _ := fs.Sub(content, "static")
	s.router.StaticFS("/static", http.FS(staticFiles))

	// Web UI routes
	s.router.GET("/", s.Homepage)
	ui := s.router.Group("/")
	{
		experiments := ui.Group("/experiments")
		{
			experiments.GET("", s.ExperimentsPage)
			experiments.GET("/new", s.ExperimentsCreate)
			experiments.GET("/:id", s.ExperimentsDetailPage)
			experiments.GET("/:id/tasks/:taskID", s.TasksDetailPage)
		}

		runs := ui.Group("/runs")
		{
			runs.GET("/:id/results", s.RunsResultsPage)
		}

		tasks := ui.Group("/tasks")
		{
			tasks.GET("", s.TasksPage)
			tasks.GET("/new", s.TaskCreatePage)
		}
	}

	// TODO: Add swagger routes for API documentation

	// API Routes
	v1 := s.router.Group("/v1")
	{
		// Status/Heartbeat endpoint
		v1.GET("/status", s.Status)

		// Documents endpoint
		documents := v1.Group("/documents")
		{
			documents.GET("/", s.ListDocuments)
			documents.GET("/:id", s.GetDocument)
		}

		// Models endpoint
		models := v1.Group("/models")
		{
			models.GET("/", s.ListModels)
			models.POST("/", s.CreateModel)
			models.GET("/:id", s.GetModel)
			models.PUT("/:id", s.UpdateModel)
			models.DELETE("/:id", s.DeleteModel)
		}

		// Experiments endpoint
		experiments := v1.Group("/experiments")
		{
			experiments.GET("/", s.ListExperiments)
			experiments.POST("/", s.CreateExperiment)
			experiments.GET("/:id", s.GetExperiment)
			experiments.PUT("/:id", s.UpdateExperiment)
			experiments.DELETE("/:id", s.DeleteExperiment)
			experiments.GET("/:id/tasks", s.ListTasks)
			experiments.POST("/:id/tasks", s.CreateTask)
		}

		// Tasks endpoint
		tasks := v1.Group("/tasks")
		{
			tasks.GET("/:id", s.GetTask)
			tasks.PUT("/:id", s.UpdateTask)
			tasks.DELETE("/:id", s.DeleteTask)
			tasks.GET("/:id/testcases", s.ListTestCases)
			tasks.POST("/:id/testcases", s.CreateTestCase)
			tasks.GET("/:id/runs", s.ListRuns)
			tasks.POST("/:id/runs", s.CreateRun)
			tasks.GET("/:id/prompts", s.ListPromptTemplates)
			tasks.POST("/:id/prompts", s.CreatePromptTemplate)
		}

		// Prompt templates endpoint
		prompts := v1.Group("/prompts")
		{
			prompts.GET("/:id", s.GetPromptTemplate)
			prompts.PUT("/:id", s.UpdatePromptTemplate)
			prompts.DELETE("/:id", s.DeletePromptTemplate)
		}

		// Test cases endpoint
		testCases := v1.Group("/testcases")
		{
			testCases.GET("/:id", s.GetTestCase)
			testCases.PUT("/:id", s.UpdateTestCase)
			testCases.DELETE("/:id", s.DeleteTestCase)
		}

		// Runs endpoint
		// TODO: Cancellation endpoint
		runs := v1.Group("/runs")
		{
			runs.GET("/:id", s.GetRun)
			runs.DELETE("/:id", s.DeleteRun)
			runs.GET("/:id/results", s.ListModelResults)
		}

		// Task templates endpoint
		taskTemplates := v1.Group("/tasktemplates")
		{
			taskTemplates.GET("/", s.ListTaskTemplates)
			taskTemplates.GET("/:id", s.GetTaskTemplate)
		}
	}

	return nil
}
