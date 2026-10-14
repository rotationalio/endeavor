package server

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	web "go.rtnl.ai/endeavor/pkg/web/compass"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

//===========================================================================
// Authentication Pages
//===========================================================================

// LoginPage renders the page that directs the browser to Quarterdeck for authentication.
func (s *Server) LoginPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.loginPage")
	defer func() { spanEnd("rendered login page", nil) }()

	prepareURL := s.conf.Auth.PrepareLoginURL()
	if next := c.Query("next"); next != "" {
		params := url.Values{}
		params.Set("next", next)
		prepareURL.RawQuery = params.Encode()
	}

	ctx := scene.New(c)
	ctx["PrepareLoginURL"] = prepareURL.String()
	c.HTML(http.StatusOK, "auth/login/login.html", ctx)
}

//===========================================================================
// Forgot/Reset Password Pages
//===========================================================================

const (
	ResetPasswordTokenCookie    = "reset_password_token"
	ResetPasswordTokenCookieTTL = 900 * 60 // 15m; in seconds
)

type resetPasswordURLVerification struct {
	Token string `form:"token" url:"token,omitempty" json:"token,omitempty"`
}

// ForgotPasswordPage displays the reset password form for the UI so that the user can
// enter their email address and receive a password reset link.
func (s *Server) ForgotPasswordPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.forgotPasswordPage")
	defer func() { spanEnd("rendered forgot password page", nil) }()

	c.HTML(http.StatusOK, "auth/reset/forgot.html", scene.New(c))
}

// ForgotPasswordSentPage displays the success page for the reset password
// request. Rather than using an HTMX partial, we redirect the user to this page to
// ensure they close the window (e.g. if they were logged in) and to prevent a conflict
// when cookies are reset during the password reset process.
func (s *Server) ForgotPasswordSentPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.forgotPasswordSentPage")
	defer func() { spanEnd("rendered forgot password sent page", nil) }()

	c.HTML(http.StatusOK, "auth/reset/sent.html", scene.New(c))
}

// ResetPasswordPage allows the user to enter a new password if the reset password link
// is verified and change their password as necessary.
func (s *Server) ResetPasswordPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.resetPasswordPage")
	defer func() { spanEnd("rendered reset password page", nil) }()

	// Read the token string from the URL parameters.
	in := &resetPasswordURLVerification{}
	if err := c.BindQuery(in); err != nil {
		// Debug an error here but don't worry about erroring; the token will be
		// blank and will cause a validation error when the form is submitted.
		rlog.DebugAttrs(c.Request.Context(), "could not parse query string", slog.Any("err", err))
	}

	// Set the token into a cookie so that it can be parsed when the form is submitted.
	// A cookie is more secure than using a hidden form because it cannot be accessed
	// by XSS attacks (though it could be fetched by the window.location object).
	// NOTE: no verification is performed here, just on reset-password.
	c.SetCookie(ResetPasswordTokenCookie, in.Token, ResetPasswordTokenCookieTTL, "/", s.conf.CookieDomain(), false, false)

	// Render the verify and change page
	c.HTML(http.StatusOK, "auth/reset/password.html", scene.New(c))
}

//===========================================================================
// Workspace Pages
//===========================================================================

func (s *Server) Dashboard(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.dashboard")
	defer func() { spanEnd("rendered dashboard", nil) }()

	// Clear the session
	scene.ClearSession(c)

	ctx := scene.New(c).ForPage("dashboard")

	// Determine if the setup banner should be displayed and get the message and href.
	showBanner, message, href := s.DashboardSetupBanner(c)
	ctx["ShowSetupBanner"] = showBanner
	ctx["SetupMessage"] = message
	ctx["SetupHref"] = href

	c.HTML(http.StatusOK, "workspace/dashboard/index.html", ctx)
}

func (s *Server) CompassIndexPage(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	_, _, spanEnd := newSpan(c, "ui.compassIndexPage")
	defer func() { spanEnd("rendered compass index", nil) }()

	// Ensure there is a default provider.
	out := scene.New(c).ForPage("compass")
	if _, err := s.store.RetrieveDefaultProvider(c.Request.Context()); err != nil {
		if errors.Is(err, errors.ErrNoDefaultProvider) {
			out["ProviderRequired"] = true
		} else {
			return s.ReplyStoreError(err, resource.Provider)
		}
	}

	out["Compass"] = web.GetCompassPageData(c.Request.URL.Path)
	c.HTML(http.StatusOK, "workspace/compass/index.html", out)
	return nil
}

func (s *Server) CompassTasksPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.compassTasksPage")
	defer func() { spanEnd("rendered compass tasks", nil) }()

	ctx := scene.New(c).ForPage("compass")
	ctx["Compass"] = web.GetCompassPageData(c.Request.URL.Path)
	c.HTML(http.StatusOK, "workspace/compass/tasks.html", ctx)
}

func (s *Server) CompassTestCasesPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.compassTestCasesPage")
	defer func() { spanEnd("rendered compass test cases", nil) }()

	// Clear the session
	scene.ClearSession(c)

	ctx := scene.New(c).ForPage("compass")
	ctx["Compass"] = web.GetCompassPageData(c.Request.URL.Path)
	c.HTML(http.StatusOK, "workspace/compass/testcases.html", ctx)
}

func (s *Server) CompassExperimentsPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.compassExperimentsPage")
	defer func() { spanEnd("rendered compass experiments", nil) }()

	// Clear the session
	scene.ClearSession(c)

	ctx := scene.New(c).ForPage("compass")
	ctx["Compass"] = web.GetCompassPageData(c.Request.URL.Path)
	c.HTML(http.StatusOK, "workspace/compass/experiments.html", ctx)
}

func (s *Server) CompassTeamPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.compassTeamPage")
	defer func() { spanEnd("rendered compass team", nil) }()

	// Clear the session
	scene.ClearSession(c)

	ctx := scene.New(c).ForPage("compass")
	ctx["Compass"] = web.GetCompassPageData(c.Request.URL.Path)
	c.HTML(http.StatusOK, "workspace/compass/team.html", ctx)
}

func (s *Server) AgentsPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.agentsPage")
	defer func() { spanEnd("rendered agents page", nil) }()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/agents/index.html", scene.New(c).ForPage("agents"))
}

func (s *Server) ModelRegistryPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.llmRegistryPage")
	defer func() { spanEnd("rendered LLM registry", nil) }()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/registry/index.html", scene.New(c).ForPage("registry"))
}

func (s *Server) ModelDetailPage(c *gin.Context) {
	var (
		err   error
		llmID ulid.ULID
	)
	ctx, span, spanEnd := newSpan(c, "ui.llmDetailPage")
	defer func() { spanEnd("rendered LLM detail", err) }()

	// Parse the LLM ID from the URL parameters
	if llmID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Reply{Success: false, Error: "LLM not found"})
		return
	}
	span.SetAttributes(attrs.ULID(resource.Model, llmID))

	out := scene.New(c).ForPage("llms")
	out["ID"] = llmID

	if model, err := s.store.RetrieveModel(ctx, llmID); err == nil {
		out["Name"] = model.Name
	}

	c.HTML(http.StatusOK, "workspace/registry/detail.html", out)
}

func (s *Server) ToolsPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.toolsPage")
	defer func() { spanEnd("rendered tools page", nil) }()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/tools/index.html", scene.New(c).ForPage("tools"))
}

func (s *Server) ToolCreatePage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.toolCreatePage")
	defer func() { spanEnd("rendered tool create", nil) }()

	scene.ClearSession(c)
	c.HTML(http.StatusOK, "workspace/tools/new.html", scene.New(c).ForPage("tools"))
}

func (s *Server) ToolCreateServerPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.toolCreateServerPage")
	defer func() { spanEnd("rendered tool create server", nil) }()

	scene.ClearSession(c)
	c.HTML(http.StatusOK, "workspace/tools/server.html", scene.New(c).ForPage("tools"))
}

func (s *Server) ToolDetailPage(c *gin.Context) {
	var (
		err           error
		integrationID ulid.ULID
	)
	ctx, span, spanEnd := newSpan(c, "ui.toolDetailPage")
	defer func() { spanEnd("rendered tool detail", err) }()

	if integrationID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Reply{Success: false, Error: "integration id is required"})
		return
	}
	span.SetAttributes(attrs.ULID(resource.Integration, integrationID))

	out := scene.New(c).ForPage("tools")
	out["ID"] = integrationID

	if integration, err := s.store.RetrieveIntegration(ctx, integrationID); err == nil {
		out["Name"] = integration.Name
	}

	c.HTML(http.StatusOK, "workspace/tools/detail.html", out)
}

// TeamPage renders the current workspace's team settings.
func (s *Server) TeamPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.teamPage")
	defer func() { spanEnd("rendered team page", nil) }()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/team/index.html", scene.New(c).ForPage("team"))
}

func (s *Server) WorkspaceSettingsPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.workspaceSettingsPage")
	defer func() { spanEnd("rendered workspace settings", nil) }()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/settings/index.html", scene.New(c).ForPage("settings"))
}

func (s *Server) GovernancePage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.governancePage")
	defer func() { spanEnd("rendered governance page", nil) }()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/governance/index.html", scene.New(c).ForPage("governance"))
}

func (s *Server) MediaPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.mediaPage")
	defer func() { spanEnd("rendered media page", nil) }()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/media/index.html", scene.New(c).ForPage("media"))
}

func (s *Server) ProviderDetailPage(c *gin.Context) {
	var (
		err        error
		providerID ulid.ULID
		identifier any
	)
	ctx, span, spanEnd := newSpan(c, "ui.providerDetailPage")
	defer func() { spanEnd("rendered provider detail page", err) }()

	if providerID, err = ulid.Parse(c.Param("id")); err == nil {
		identifier = providerID
	} else {
		identifier = c.Param("id")
	}

	if providerID, err = s.store.ProviderExists(ctx, identifier); err != nil {
		s.NotFound(c)
		return
	}
	span.SetAttributes(attrs.ULID(resource.Provider, providerID))

	out := scene.New(c).ForPage("providers")
	out["ID"] = providerID

	if provider, err := s.store.RetrieveProvider(ctx, providerID); err == nil {
		out["Name"] = provider.Name
	}

	c.HTML(http.StatusOK, "workspace/providers/detail.html", out)
}

func (s *Server) ActivityPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.activityPage")
	defer func() { spanEnd("rendered activity page", nil) }()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/activity/index.html", scene.New(c).ForPage("activity"))
}

func (s *Server) DataPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.dataPage")
	defer func() { spanEnd("rendered data page", nil) }()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/data/index.html", scene.New(c).ForPage("data"))
}

//===========================================================================
// Workspace Helpers
//===========================================================================

// Retrieve the LLM and team member counts and determine if the banner should be displayed. If yes, set the message and href that will inform users what to do next.
func (s *Server) DashboardSetupBanner(c *gin.Context) (showBanner bool, message string, href string) {
	var err error
	_, _, spanEnd := newSpan(c, "ui.dashboardSetupBanner")
	defer func() { spanEnd("rendered dashboard setup banner", err) }()

	// FIXME: (v2-store) re-enable dashboard setup counts when storev2 equivalent lands.
	setupLLM := false
	setupTeam := false

	showBanner = setupLLM || setupTeam

	if showBanner {
		if setupLLM {
			message = "Configure LLMs to get the most from your agents"
			href = "/registry"
		} else {
			message = "Give team members access to get the most from your agents"
			href = "/team"
		}
	}

	return showBanner, message, href
}

//===========================================================================
// Studio Pages
//===========================================================================

func (s *Server) AgentsDetailPage(c *gin.Context) {
	var (
		err        error
		agentID    ulid.ULID
		identifier any
	)
	ctx, span, spanEnd := newSpan(c, "ui.agentsDetailPage")
	defer func() { spanEnd("rendered agent detail", err) }()

	// Parse the agent ID from the slug
	if agentID, err = ulid.Parse(c.Param("id")); err == nil {
		identifier = agentID
	} else {
		identifier = c.Param("id")
	}

	if agentID, err = s.store.AgentExists(ctx, identifier); err != nil {
		s.NotFound(c)
		return
	}
	span.SetAttributes(attrs.ULID(resource.Agent, agentID))

	// Ensure the agent has been added to the session.
	s.BindStudioSession(c, StudioViewAgent(agentID))

	out := scene.New(c).ForPage("dashboard")
	out["ID"] = agentID
	out["Slug"] = scene.GetSession(c).AgentSlug
	c.HTML(http.StatusOK, "studio/dashboard/index.html", out)
}

func (s *Server) ExperimentsPage(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err   error
		tasks []*models.Task
	)

	s.BindStudioSession(c, StudioListView())
	out := scene.New(c).ForPage("experiments")

	// Get the tasks for the agent.
	if session := scene.GetSession(c); session != nil && session.AgentID != nil {
		in := &api.TaskListQuery{}
		in.PageSize = 1000

		if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
			filter := in.Filter(DefaultListOrder).And("agent_id", filter.Eq, *session.AgentID)
			if cursor, err := tx.ListTasks(filter); err != nil {
				return err
			} else {
				if tasks, err = cursor.List(); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return s.ReplyStoreError(err, resource.Task)
		}

		// Add tasks and agent ID to the scene.
		out["Tasks"] = api.NewTaskList(tasks, &in.PageQuery).Tasks
		out["AgentID"] = session.AgentID
	}

	c.HTML(http.StatusOK, "studio/experiments/index.html", out)
	return nil
}

func (s *Server) ExperimentsEdit(c *gin.Context) {
	var (
		err          error
		experimentID ulid.ULID
		identifier   any
	)
	ctx, span, spanEnd := newSpan(c, "ui.experimentsEdit")
	defer func() { spanEnd("rendered experiment edit", err) }()

	if experimentID, err = ulid.Parse(c.Param("id")); err == nil {
		identifier = experimentID
	} else {
		identifier = c.Param("id")
	}

	if experimentID, err = s.store.ExperimentExists(ctx, identifier); err != nil {
		s.NotFound(c)
		return
	}
	span.SetAttributes(attrs.ULID(resource.Experiment, experimentID))

	// Ensure the experiment has been added to the session.
	s.BindStudioSession(c, StudioViewExperiment(experimentID))

	// Generate the scene and pass the experiment ID.
	out := scene.New(c).ForPage("experiments")
	out["ID"] = experimentID
	out["Slug"] = scene.GetSession(c).ExperimentSlug
	out["ExperimentCreated"] = c.Query("created") != ""

	c.HTML(http.StatusOK, "studio/experiments/edit.html", out)
}

func (s *Server) ExperimentsDetailPage(c *gin.Context) {
	var (
		err          error
		experimentID ulid.ULID
		identifier   any
	)
	ctx, span, spanEnd := newSpan(c, "ui.experimentsDetailPage")
	defer func() { spanEnd("rendered experiment detail", err) }()

	if experimentID, err = ulid.Parse(c.Param("id")); err == nil {
		identifier = experimentID
	} else {
		identifier = c.Param("id")
	}

	if experimentID, err = s.store.ExperimentExists(ctx, identifier); err != nil {
		s.NotFound(c)
		return
	}
	span.SetAttributes(attrs.ULID(resource.Experiment, experimentID))

	// Ensure the experiment has been added to the session.
	s.BindStudioSession(c, StudioViewExperiment(experimentID))

	// Generate the scene and pass the experiment ID.
	out := scene.New(c).ForPage("experiments")
	out["ID"] = experimentID
	out["Slug"] = scene.GetSession(c).ExperimentSlug
	c.HTML(http.StatusOK, "studio/experiments/detail.html", out)
}

func (s *Server) EvaluationsPage(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err   error
		tasks []*models.Task
	)

	s.BindStudioSession(c, StudioListView())
	out := scene.New(c).ForPage("evaluations")

	if session := scene.GetSession(c); session != nil && session.AgentID != nil {
		in := &api.TaskListQuery{}
		in.PageSize = 1000

		if tasks, err = s.listTasks(ctx, c, session.AgentID, in); err != nil {
			return s.ReplyStoreError(err, resource.Task)
		}

		// Add tasks to the scene.
		out["Tasks"] = api.NewTaskList(tasks, &in.PageQuery).Tasks
		out["AgentID"] = session.AgentID
		out["AgentSlug"] = session.AgentSlug
		out["ID"] = session.TaskID
		out["Slug"] = session.TaskSlug
	}

	c.HTML(http.StatusOK, "studio/evaluations/index.html", out)
	return nil
}

func (s *Server) GenerationsPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.generationsPage")
	defer func() { spanEnd("rendered generations page", nil) }()

	s.bindGenerationsListSession(c)

	out := scene.New(c).ForPage("generations")
	out["ReleaseID"] = c.Query("release_id")
	out["Name"] = "Generations"
	c.HTML(http.StatusOK, "studio/generations/index.html", out)
}

// bindGenerationsListSession scopes the studio session to the release or experiment
// in the query string so breadcrumbs do not keep a leftover experiment.
func (s *Server) bindGenerationsListSession(c *gin.Context) {
	ctx := c.Request.Context()
	if releaseID, err := ulid.Parse(c.Query("release_id")); err == nil && !releaseID.IsZero() {
		release, rerr := s.store.RetrieveRelease(ctx, releaseID)
		if rerr == nil && release != nil {
			s.BindStudioSession(c, StudioViewTask(release.TaskID))
			return
		}
	}
	if experimentID, err := ulid.Parse(c.Query("experiment_id")); err == nil && !experimentID.IsZero() {
		s.BindStudioSession(c, StudioViewExperiment(experimentID))
		return
	}
	s.BindStudioSession(c, StudioListView())
}

func (s *Server) GenerationsDetailPage(c *gin.Context) {
	var (
		err   error
		genID ulid.ULID
	)
	ctx, span, spanEnd := newSpan(c, "ui.generationsDetailPage")
	defer func() { spanEnd("rendered generation detail", err) }()

	if genID, err = ulid.Parse(c.Param("id")); err != nil {
		return
	}
	span.SetAttributes(attrs.ULID(resource.Generation, genID))

	// Bind session before scene.New: [scene.Scene] carries a [scene.Session] snapshot; if we New() first
	// the template still sees the pre-cookie state (breadcrumbs, sidebar, title).
	// TODO: this would be better as a projection lookup
	generation, genErr := s.store.RetrieveGeneration(ctx, genID)
	if genErr == nil && generation != nil {
		s.bindGenerationSession(c, generation)
	}

	out := scene.New(c).ForPage("generations")
	out["ID"] = genID
	if genErr == nil && generation != nil {
		if generation.Title.Valid {
			out["Name"] = generation.Title.String
		}
	}

	if session := scene.GetSession(c); session != nil {
		out["AgentID"] = session.AgentID
		out["TaskID"] = session.TaskID
	}

	c.HTML(http.StatusOK, "studio/generations/detail.html", out)
}

// bindGenerationSession scopes the studio session to the generation's experiment
// parent, or to the release's task when the generation is production traffic.
func (s *Server) bindGenerationSession(c *gin.Context, generation *models.Generation) {
	if generation.ExperimentID.Valid && !generation.ExperimentID.ULID.IsZero() {
		s.BindStudioSession(c, StudioViewExperiment(generation.ExperimentID.ULID))
		return
	}
	if generation.ReleaseID.Valid && !generation.ReleaseID.ULID.IsZero() {
		release, err := s.store.RetrieveRelease(c.Request.Context(), generation.ReleaseID.ULID)
		if err == nil && release != nil {
			s.BindStudioSession(c, StudioViewTask(release.TaskID))
			return
		}
	}
	s.BindStudioSession(c, StudioListView())
}

func (s *Server) TasksDetailPage(c *gin.Context) {
	var (
		err        error
		taskID     ulid.ULID
		identifier any
	)
	ctx, span, spanEnd := newSpan(c, "ui.tasksDetailPage")
	defer func() { spanEnd("rendered task detail", err) }()

	// Parse the task ID from the slug
	if taskID, err = ulid.Parse(c.Param("id")); err == nil {
		identifier = taskID
	} else {
		identifier = c.Param("id")
	}

	if taskID, err = s.store.TaskExists(ctx, identifier); err != nil {
		s.NotFound(c)
		return
	}
	span.SetAttributes(attrs.ULID(resource.Task, taskID))

	// Ensure the task has been added to the session.
	s.BindStudioSession(c, StudioViewTask(taskID))
	session := scene.GetSession(c)

	// Generate the scene and pass the task ID.
	out := scene.New(c).ForPage("tasks")
	out["ID"] = taskID
	out["Slug"] = session.TaskSlug
	c.HTML(http.StatusOK, "studio/tasks/detail.html", out)
}

func (s *Server) TasksPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.tasksPage")
	defer func() { spanEnd("rendered tasks page", nil) }()

	s.BindStudioSession(c, StudioListView())

	// Set agent ID to get the list of tasks
	out := scene.New(c).ForPage("tasks")
	if session := scene.GetSession(c); session != nil {
		out["AgentID"] = session.AgentID
		out["AgentSlug"] = session.AgentSlug
	}

	c.HTML(http.StatusOK, "studio/tasks/index.html", out)
}

func (s *Server) TaskReleaseGenerationsPage(c *gin.Context) {
	var (
		err       error
		releaseID ulid.ULID
	)
	_, span, spanEnd := newSpan(c, "ui.taskReleaseGenerationsPage")
	defer func() { spanEnd("rendered task release generations page", err) }()

	if releaseID, err = ulid.Parse(c.Param("id")); err != nil {
		return
	}
	span.SetAttributes(attrs.ULID(resource.Release, releaseID))

	out := scene.New(c).ForPage("releases")
	out["ReleaseID"] = releaseID
	c.HTML(http.StatusOK, "studio/releases/index.html", out)
}

func (s *Server) TaskReleaseGenerationsDetailPage(c *gin.Context) {
	var (
		err          error
		generationID ulid.ULID
	)
	ctx, span, spanEnd := newSpan(c, "ui.taskReleaseGenerationsDetailPage")
	defer func() { spanEnd("rendered task release generations detail page", err) }()

	if generationID, err = ulid.Parse(c.Param("id")); err != nil {
		s.NotFound(c)
		return
	}
	span.SetAttributes(attrs.ULID(resource.Generation, generationID))

	// Bind session before scene.New so breadcrumbs see the task/agent context.
	generation, genErr := s.store.RetrieveGeneration(ctx, generationID)
	if genErr == nil && generation != nil {
		s.bindGenerationSession(c, generation)
	}

	out := scene.New(c).ForPage("generation-release")
	out["GenerationID"] = generationID
	out["Name"] = generation.Title.String
	if genErr == nil && generation != nil && generation.ReleaseID.Valid && !generation.ReleaseID.ULID.IsZero() {
		out["ReleaseID"] = generation.ReleaseID.ULID
	}
	c.HTML(http.StatusOK, "studio/releases/generation_detail.html", out)
}

func (s *Server) TestCasesPage(ctx context.Context, c *gin.Context) (herr *errors.HTTPError) {
	var (
		err   error
		tasks []*models.Task
	)

	s.BindStudioSession(c, StudioListView())
	out := scene.New(c).ForPage("testcases")

	if session := scene.GetSession(c); session != nil && session.AgentID != nil {
		in := &api.TaskListQuery{}
		in.PageSize = 1000

		if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
			filter := in.Filter(DefaultListOrder).And("agent_id", filter.Eq, *session.AgentID)
			if cursor, err := tx.ListTasks(filter); err != nil {
				return err
			} else {
				if tasks, err = cursor.List(); err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			return s.ReplyStoreError(err, resource.Task)
		}

		// Add tasks to the scene.
		out["Tasks"] = api.NewTaskList(tasks, &in.PageQuery).Tasks
		out["AgentID"] = session.AgentID
		out["AgentSlug"] = session.AgentSlug
	}

	c.HTML(http.StatusOK, "studio/testcases/index.html", out)
	return nil
}

func (s *Server) WorkflowsPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.workflowsPage")
	defer func() { spanEnd("rendered workflows page", nil) }()

	c.HTML(http.StatusOK, "studio/workflows/index.html", scene.New(c).ForPage("workflows"))
}

func (s *Server) EnvironmentsPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.environmentsPage")
	defer func() { spanEnd("rendered environments page", nil) }()

	c.HTML(http.StatusOK, "studio/environments/index.html", scene.New(c).ForPage("environments"))
}

func (s *Server) RegistryPage(c *gin.Context) {
	_, _, spanEnd := newSpan(c, "ui.registryPage")
	defer func() { spanEnd("rendered registry page", nil) }()

	c.HTML(http.StatusOK, "studio/registry/index.html", scene.New(c).ForPage("registry"))
}

// listTasks lists the tasks for the given agent ID.
func (s *Server) listTasks(ctx context.Context, c *gin.Context, agentID *ulid.ULID, in *api.TaskListQuery) (tasks []*models.Task, err error) {
	if err = s.store.WithReadOnly(ctx, func(tx *store.Txn) error {
		filter := in.Filter(DefaultListOrder).And("agent_id", filter.Eq, *agentID)
		if cursor, err := tx.ListTasks(filter); err != nil {
			return err
		} else {
			if tasks, err = cursor.List(); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, s.ReplyStoreError(err, resource.Task)
	}
	return tasks, nil
}
