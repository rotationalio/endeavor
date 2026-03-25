package server

import (
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/endeavor/pkg/api/v1/verification"
	web "go.rtnl.ai/endeavor/pkg/web/compass"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

//===========================================================================
// Authentication Pages
//===========================================================================

func (s *Server) LoginPage(c *gin.Context) {
	_, span := Span(c, "ui.loginPage")
	defer span.End()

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
	ResetPasswordTokenCookieTTL = 900 * time.Second
)

// ForgotPasswordPage displays the reset password form for the UI so that the user can
// enter their email address and receive a password reset link.
func (s *Server) ForgotPasswordPage(c *gin.Context) {
	_, span := Span(c, "ui.forgotPasswordPage")
	defer span.End()

	c.HTML(http.StatusOK, "auth/reset/forgot.html", scene.New(c))
}

// ForgotPasswordSentPage displays the success page for the reset password
// request. Rather than using an HTMX partial, we redirect the user to this page to
// ensure they close the window (e.g. if they were logged in) and to prevent a conflict
// when cookies are reset during the password reset process.
func (s *Server) ForgotPasswordSentPage(c *gin.Context) {
	_, span := Span(c, "ui.forgotPasswordSentPage")
	defer span.End()

	c.HTML(http.StatusOK, "auth/reset/sent.html", scene.New(c))
}

// ResetPasswordPage allows the user to enter a new password if the reset password link
// is verified and change their password as necessary.
func (s *Server) ResetPasswordPage(c *gin.Context) {
	_, span := Span(c, "ui.resetPasswordPage")
	defer span.End()

	// Read the token string from the URL parameters.
	in := &verification.URLVerification{}
	if err := c.BindQuery(in); err != nil {
		// Debug an error here but don't worry about erroring; the token will be
		// blank and will cause a validation error when the form is submitted.
		rlog.DebugAttrs(c.Request.Context(), "could not parse query string", slog.Any("err", err))
	}

	// Set the token into a cookie so that it can be parsed when the form is submitted.
	// A cookie is more secure than using a hidden form because it cannot be accessed
	// by XSS attacks (though it could be fetched by the window.location object).
	// NOTE: no verification is performed here, just on reset-password.
	c.SetCookie(ResetPasswordTokenCookie, in.Token, int(ResetPasswordTokenCookieTTL), "/", s.conf.CookieDomain(), false, false)

	// Render the verify and change page
	c.HTML(http.StatusOK, "auth/reset/password.html", scene.New(c))
}

//===========================================================================
// Workspace Pages
//===========================================================================

func (s *Server) Dashboard(c *gin.Context) {
	_, span := Span(c, "ui.dashboard")
	defer span.End()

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

func (s *Server) CompassIndexPage(c *gin.Context) {
	_, span := Span(c, "ui.compassIndexPage")
	defer span.End()

	// Clear the session
	scene.ClearSession(c)

	ctx := scene.New(c).ForPage("compass")
	ctx["Compass"] = web.GetCompassPageData(c.Request.URL.Path)
	c.HTML(http.StatusOK, "workspace/compass/index.html", ctx)
}

func (s *Server) CompassPreviewAgentPage(c *gin.Context) {
	_, span := Span(c, "ui.compassPreviewAgentPage")
	defer span.End()

	// Clear the session
	scene.ClearSession(c)

	ctx := scene.New(c).ForPage("compass")
	ctx["Compass"] = web.GetCompassPageData(c.Request.URL.Path)
	c.HTML(http.StatusOK, "workspace/compass/preview_agent.html", ctx)
}

func (s *Server) CompassTasksPage(c *gin.Context) {
	_, span := Span(c, "ui.compassTasksPage")
	defer span.End()

	// Clear the session
	scene.ClearSession(c)

	ctx := scene.New(c).ForPage("compass")
	ctx["Compass"] = web.GetCompassPageData(c.Request.URL.Path)
	c.HTML(http.StatusOK, "workspace/compass/tasks.html", ctx)
}

func (s *Server) CompassTestCasesPage(c *gin.Context) {
	_, span := Span(c, "ui.compassTestCasesPage")
	defer span.End()

	// Clear the session
	scene.ClearSession(c)

	ctx := scene.New(c).ForPage("compass")
	ctx["Compass"] = web.GetCompassPageData(c.Request.URL.Path)
	c.HTML(http.StatusOK, "workspace/compass/testcases.html", ctx)
}

func (s *Server) CompassExperimentsPage(c *gin.Context) {
	_, span := Span(c, "ui.compassExperimentsPage")
	defer span.End()

	// Clear the session
	scene.ClearSession(c)

	ctx := scene.New(c).ForPage("compass")
	ctx["Compass"] = web.GetCompassPageData(c.Request.URL.Path)
	c.HTML(http.StatusOK, "workspace/compass/experiments.html", ctx)
}

func (s *Server) CompassTeamPage(c *gin.Context) {
	_, span := Span(c, "ui.compassTeamPage")
	defer span.End()

	// Clear the session
	scene.ClearSession(c)

	ctx := scene.New(c).ForPage("compass")
	ctx["Compass"] = web.GetCompassPageData(c.Request.URL.Path)
	c.HTML(http.StatusOK, "workspace/compass/team.html", ctx)
}

func (s *Server) AgentsPage(c *gin.Context) {
	_, span := Span(c, "ui.agentsPage")
	defer span.End()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/agents/index.html", scene.New(c).ForPage("agents"))
}

func (s *Server) LLMRegistryPage(c *gin.Context) {
	_, span := Span(c, "ui.llmRegistryPage")
	defer span.End()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/registry/index.html", scene.New(c).ForPage("registry"))
}

func (s *Server) LLMDetailPage(c *gin.Context) {
	ctx, span := Span(c, "ui.llmDetailPage")
	defer span.End()

	var (
		err   error
		llmID ulid.ULID
	)

	// Parse the LLM ID from the URL parameters
	if llmID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("LLM not found"))
		return
	}

	out := scene.New(c).ForPage("llms")
	out["ID"] = llmID

	if llm, err := s.store.RetrieveLLM(ctx, llmID); err == nil {
		out["Name"] = llm.Name
	}

	c.HTML(http.StatusOK, "workspace/registry/detail.html", out)
}

func (s *Server) ToolsPage(c *gin.Context) {
	_, span := Span(c, "ui.toolsPage")
	defer span.End()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/tools/index.html", scene.New(c).ForPage("tools"))
}

func (s *Server) ToolCreatePage(c *gin.Context) {
	_, span := Span(c, "ui.toolCreatePage")
	defer span.End()

	scene.ClearSession(c)
	c.HTML(http.StatusOK, "workspace/tools/new.html", scene.New(c).ForPage("tools"))
}

func (s *Server) ToolCreateServerPage(c *gin.Context) {
	_, span := Span(c, "ui.toolCreateServerPage")
	defer span.End()

	scene.ClearSession(c)
	c.HTML(http.StatusOK, "workspace/tools/server.html", scene.New(c).ForPage("tools"))
}

func (s *Server) ToolDetailPage(c *gin.Context) {
	ctx, span := Span(c, "ui.toolDetailPage")
	defer span.End()

	var (
		err           error
		integrationID ulid.ULID
	)

	if integrationID, err = ulid.Parse(c.Param("id")); err != nil {
		c.JSON(http.StatusNotFound, api.Error("integration not found"))
		return
	}

	out := scene.New(c).ForPage("tools")
	out["ID"] = integrationID

	if integration, err := s.store.RetrieveIntegration(ctx, integrationID); err == nil {
		out["Name"] = integration.Name
	}

	c.HTML(http.StatusOK, "workspace/tools/detail.html", out)
}

func (s *Server) TeamPage(c *gin.Context) {
	_, span := Span(c, "ui.teamPage")
	defer span.End()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/team/index.html", scene.New(c).ForPage("team"))
}

func (s *Server) WorkspaceSettingsPage(c *gin.Context) {
	_, span := Span(c, "ui.workspaceSettingsPage")
	defer span.End()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/settings/index.html", scene.New(c).ForPage("settings"))
}

func (s *Server) GovernancePage(c *gin.Context) {
	_, span := Span(c, "ui.governancePage")
	defer span.End()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/governance/index.html", scene.New(c).ForPage("governance"))
}

func (s *Server) ActivityPage(c *gin.Context) {
	_, span := Span(c, "ui.activityPage")
	defer span.End()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/activity/index.html", scene.New(c).ForPage("activity"))
}

func (s *Server) DataPage(c *gin.Context) {
	_, span := Span(c, "ui.dataPage")
	defer span.End()

	// Clear the session
	scene.ClearSession(c)

	c.HTML(http.StatusOK, "workspace/data/index.html", scene.New(c).ForPage("data"))
}

//===========================================================================
// Workspace Helpers
//===========================================================================

// Retrieve the LLM and team member counts and determine if the banner should be displayed. If yes, set the message and href that will inform users what to do next.
func (s *Server) DashboardSetupBanner(c *gin.Context) (showBanner bool, message string, href string) {
	ctx, span := Span(c, "ui.dashboardSetupBanner")
	defer span.End()

	counts, err := s.store.RetrieveDashboardSetupBannerCounts(ctx)
	if err != nil {
		rlog.ErrorAttrs(ctx, "could not retrieve dashboard setup banner counts", slog.Any("err", err))
		return false, "", "#"
	}

	setupLLM := counts.LLMCount == 0
	setupTeam := counts.TeamMemberCount <= 1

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
	ctx, span := Span(c, "ui.agentsDetailPage")
	defer span.End()

	var (
		err     error
		agentID ulid.ULID
	)

	// Parse the agent ID from the slug
	var identifier any
	if agentID, err = ulid.Parse(c.Param("id")); err == nil {
		identifier = agentID
	} else {
		identifier = c.Param("id")
	}

	if agentID, err = s.store.AgentExists(ctx, identifier); err != nil {
		s.NotFound(c)
		return
	}

	// Ensure the agent has been added to the session.
	s.AgentSession(c, agentID)

	out := scene.New(c).ForPage("dashboard")
	out["ID"] = agentID
	out["Slug"] = scene.GetSession(c).AgentSlug
	out["CompassURL"] = s.conf.CompassURL
	c.HTML(http.StatusOK, "studio/dashboard/index.html", out)
}

func (s *Server) ExperimentsPage(c *gin.Context) {
	_, span := Span(c, "ui.experimentsPage")
	defer span.End()

	out := scene.New(c).ForPage("experiments")

	// Set task ID to get the list of experiments
	if session := scene.GetSession(c); session != nil {
		out["AgentID"] = session.AgentID
		out["AgentSlug"] = session.AgentSlug
		out["TaskID"] = session.TaskID
		out["TaskSlug"] = session.TaskSlug
	}

	c.HTML(http.StatusOK, "studio/experiments/index.html", out)
}

func (s *Server) ExperimentsCreate(c *gin.Context) {
	ctx, span := Span(c, "ui.experimentsCreate")
	defer span.End()

	out := scene.New(c).ForPage("experiments")

	// Get the agent created date to display in the experiment form.
	if session := scene.GetSession(c); session != nil && session.AgentID != nil {
		if agent, err := s.store.RetrieveAgent(ctx, *session.AgentID); err == nil {
			out["AgentCreated"] = agent.Created
		}
	}
	c.HTML(http.StatusOK, "studio/experiments/create.html", out)
}

func (s *Server) ExperimentsEdit(c *gin.Context) {
	ctx, span := Span(c, "ui.experimentsEdit")
	defer span.End()

	var (
		err          error
		experimentID ulid.ULID
	)

	var identifier any
	if experimentID, err = ulid.Parse(c.Param("id")); err == nil {
		identifier = experimentID
	} else {
		identifier = c.Param("id")
	}

	if experimentID, err = s.store.ExperimentExists(ctx, identifier); err != nil {
		s.NotFound(c)
		return
	}

	// Ensure the experiment has been added to the session.
	s.SetSessionExperiment(c, experimentID)

	// Generate the scene and pass the experiment ID.
	out := scene.New(c).ForPage("experiments")
	out["ID"] = experimentID
	out["Slug"] = scene.GetSession(c).ExperimentSlug

	c.HTML(http.StatusOK, "studio/experiments/edit.html", out)
}

func (s *Server) ExperimentsDetailPage(c *gin.Context) {
	ctx, span := Span(c, "ui.experimentsDetailPage")
	defer span.End()

	var (
		err          error
		experimentID ulid.ULID
	)

	var identifier any
	if experimentID, err = ulid.Parse(c.Param("id")); err == nil {
		identifier = experimentID
	} else {
		identifier = c.Param("id")
	}

	if experimentID, err = s.store.ExperimentExists(ctx, identifier); err != nil {
		s.NotFound(c)
		return
	}

	// Ensure the experiment has been added to the session.
	s.SetSessionExperiment(c, experimentID)

	// Generate the scene and pass the experiment ID.
	out := scene.New(c).ForPage("experiments")
	out["ID"] = experimentID
	out["Slug"] = scene.GetSession(c).ExperimentSlug
	c.HTML(http.StatusOK, "studio/experiments/detail.html", out)
}

func (s *Server) GenerationsDetailPage(c *gin.Context) {
	ctx, span := Span(c, "ui.generationsDetailPage")
	defer span.End()

	var (
		err   error
		genID ulid.ULID
	)

	if genID, err = ulid.Parse(c.Param("id")); err != nil {
		return
	}

	out := scene.New(c).ForPage("generations")
	out["ID"] = genID

	// TODO: this would be better as a projection lookup
	if generation, err := s.store.RetrieveGeneration(ctx, genID); err == nil {
		out["Name"] = generation.Name
	}

	c.HTML(http.StatusOK, "studio/generations/detail.html", out)
}

func (s *Server) TasksDetailPage(c *gin.Context) {
	ctx, span := Span(c, "ui.tasksDetailPage")
	defer span.End()

	var (
		err    error
		taskID ulid.ULID
	)

	// Parse the task ID from the slug
	var identifier any
	if taskID, err = ulid.Parse(c.Param("id")); err == nil {
		identifier = taskID
	} else {
		identifier = c.Param("id")
	}

	if taskID, err = s.store.TaskExists(ctx, identifier); err != nil {
		s.NotFound(c)
		return
	}

	// Ensure the task has been added to the session.
	s.SetSessionTask(c, taskID)
	session := scene.GetSession(c)

	// Generate the scene and pass the task ID.
	out := scene.New(c).ForPage("tasks")
	out["ID"] = taskID
	out["Slug"] = session.TaskSlug
	out["InputType"] = session.InputType
	c.HTML(http.StatusOK, "studio/tasks/detail.html", out)
}

func (s *Server) TasksPage(c *gin.Context) {
	_, span := Span(c, "ui.tasksPage")
	defer span.End()

	// Set agent ID to get the list of tasks
	out := scene.New(c).ForPage("tasks")
	if session := scene.GetSession(c); session != nil {
		out["AgentID"] = session.AgentID
		out["AgentSlug"] = session.AgentSlug
	}

	c.HTML(http.StatusOK, "studio/tasks/index.html", out)
}

func (s *Server) TestCasesPage(c *gin.Context) {
	_, span := Span(c, "ui.testCasesPage")
	defer span.End()

	// Set task ID to get the list of test cases
	out := scene.New(c).ForPage("testcases")
	if session := scene.GetSession(c); session != nil {
		out["AgentID"] = session.AgentID
		out["AgentSlug"] = session.AgentSlug
		out["ID"] = session.TaskID
		out["Slug"] = session.TaskSlug
	}

	c.HTML(http.StatusOK, "studio/testcases/index.html", out)
}

func (s *Server) WorkflowsPage(c *gin.Context) {
	_, span := Span(c, "ui.workflowsPage")
	defer span.End()

	c.HTML(http.StatusOK, "studio/workflows/index.html", scene.New(c).ForPage("workflows"))
}

func (s *Server) EnvironmentsPage(c *gin.Context) {
	_, span := Span(c, "ui.environmentsPage")
	defer span.End()

	c.HTML(http.StatusOK, "studio/environments/index.html", scene.New(c).ForPage("environments"))
}

func (s *Server) RegistryPage(c *gin.Context) {
	_, span := Span(c, "ui.registryPage")
	defer span.End()

	c.HTML(http.StatusOK, "studio/registry/index.html", scene.New(c).ForPage("registry"))
}
