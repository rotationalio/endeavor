package server

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// StudioView selects what to bind in [Server.BindStudioSession]. For normal studio pages set
// exactly one of Agent, Task, or Experiment via [StudioViewAgent], [StudioViewTask], or
// [StudioViewExperiment] (or the struct directly). The most specific non-nil field wins if more
// than one is set. Use [StudioListView] (zero value) for /tasks, /experiments, /test-cases so the
// last agent is restored from [scene.GetStudioAgentHint] when the main session is empty. Workspace
// pages should still call [scene.ClearSession] so the list routes rely on the hint, not a stale
// full session.
type StudioView struct {
	Agent      *ulid.ULID
	Task       *ulid.ULID
	Experiment *ulid.ULID
}

// StudioListView is for /tasks, /experiments, /test-cases and any route with no resource id
// in the path that should still have an agent in the scene when possible.
func StudioListView() StudioView { return StudioView{} }

// StudioViewAgent is for the agent dashboard (/agents/:id).
func StudioViewAgent(agentID ulid.ULID) StudioView { x := agentID; return StudioView{Agent: &x} }

// StudioViewTask is for task detail, task-scoped htmx, and similar.
func StudioViewTask(taskID ulid.ULID) StudioView { x := taskID; return StudioView{Task: &x} }

// StudioViewExperiment is for experiment pages, or any context where the experiment id is
// the canonical scope (e.g. generation detail under an experiment).
func StudioViewExperiment(experimentID ulid.ULID) StudioView {
	x := experimentID
	return StudioView{Experiment: &x}
}

// BindStudioSession loads models as needed, writes the session cookie, and updates the
// last-agent hint. This is the only entry point page handlers need for normal studio session binding.
func (s *Server) BindStudioSession(c *gin.Context, view StudioView) {
	switch {
	case view.Experiment != nil:
		s.bindSessionExperiment(c, *view.Experiment)
	case view.Task != nil:
		s.bindSessionTask(c, *view.Task)
	case view.Agent != nil:
		s.bindSessionAgent(c, *view.Agent)
	default:
		s.bindSessionListHint(c)
	}
}

// UpdateAgentSession refreshes agent name and slug in the session after an in-place API update
// (e.g. HTMX) when the session already points at that agent. It does not perform a full bind; new
// pages should use [BindStudioSession] with [StudioViewAgent] instead.
func (s *Server) UpdateAgentSession(c *gin.Context, agent *models.Agent) {
	session := scene.GetSession(c)
	if session == nil {
		session = &scene.Session{}
	}

	if session.AgentID != nil && *session.AgentID == agent.ID {
		session.Agent = agent.Name
		session.AgentSlug = agent.Slug
		scene.SetSession(c, session)
	}
}

// UpdateTaskSession refreshes task name and slug after an in-place API update.
func (s *Server) UpdateTaskSession(c *gin.Context, task *models.Task) {
	session := scene.GetSession(c)
	if session == nil {
		session = &scene.Session{}
	}

	if session.TaskID != nil && *session.TaskID == task.ID {
		session.Task = task.Name
		session.TaskSlug = task.Slug
		scene.SetSession(c, session)
	}
}

// UpdateExperimentSession refreshes experiment name and slug after an in-place API update.
func (s *Server) UpdateExperimentSession(c *gin.Context, experiment *models.Experiment) {
	session := scene.GetSession(c)
	if session == nil {
		session = &scene.Session{}
	}

	if session.ExperimentID != nil && *session.ExperimentID == experiment.ID {
		session.Experiment = experiment.Name
		session.ExperimentSlug = experiment.Slug
		scene.SetSession(c, session)
	}
}

// ############################################################################
// Private Session API
// ############################################################################

// bindSessionAgent ensures agent fields and hint for the given agent id.
func (s *Server) bindSessionAgent(c *gin.Context, agentID ulid.ULID) {
	session := scene.GetSession(c)
	if session == nil {
		session = &scene.Session{}
	}

	if session.AgentID == nil || *session.AgentID != agentID {
		session.AgentID = &agentID

		agent, err := s.store.RetrieveAgent(c.Request.Context(), agentID)
		if err != nil {
			rlog.WarnAttrs(c.Request.Context(), "could not retrieve agent for session", slog.Any("err", err))
			return
		}

		// TODO: set user specific task pins
		session.Agent = agent.Name
		session.AgentSlug = agent.Slug
	}

	scene.SetSession(c, session)
	scene.SetStudioAgentHint(c, agentID)
}

// applyTaskToSession sets task fields on the in-memory [scene.Session] and puts it in the Gin
// context (without emitting a `Set-Cookie` yet) so [bindSessionAgent] sees the task, then binds
// the parent agent. Experiment fields are cleared so a leftover experiment does not stay in
// the trail when the view is task- or release-scoped. [bindSessionExperiment] restores them.
// A single [scene.SetSession] from [bindSessionAgent] then writes the cookie.
func (s *Server) applyTaskToSession(c *gin.Context, task *models.Task) {
	session := scene.GetSession(c)
	if session == nil {
		session = &scene.Session{}
	}

	session.TaskID = &task.ID
	session.Task = task.Name
	session.TaskSlug = task.Slug
	session.ExperimentID = nil
	session.Experiment = ""
	session.ExperimentSlug = ""

	// Expose the task in context for [bindSessionAgent] but do not call [scene.SetSession] yet: that
	// would emit a `Set-Cookie` before the agent name is loaded, and the response could carry two
	// `session` cookies (browsers and tests that read the final snapshot would see incomplete data).
	c.Set(scene.SessionCookie, session)
	s.bindSessionAgent(c, task.AgentID)
}

// bindSessionTask ensures task fields and hint for the given task id.
func (s *Server) bindSessionTask(c *gin.Context, taskID ulid.ULID) {
	task, err := s.store.RetrieveTask(c.Request.Context(), taskID)
	if err != nil {
		rlog.WarnAttrs(c.Request.Context(), "could not retrieve task for session", slog.Any("err", err))
		return
	}
	s.applyTaskToSession(c, task)
}

// bindSessionExperiment ensures experiment fields and hint for the given experiment id.
func (s *Server) bindSessionExperiment(c *gin.Context, experimentID ulid.ULID) {
	ctx := c.Request.Context()
	experiment, err := s.store.RetrieveExperiment(ctx, experimentID)
	if err != nil {
		rlog.WarnAttrs(ctx, "could not retrieve experiment for session", slog.Any("err", err))
		return
	}

	task, err := s.store.RetrieveTask(ctx, experiment.TaskID)
	if err != nil {
		rlog.WarnAttrs(ctx, "could not retrieve task for session", slog.Any("err", err))
		return
	}
	s.applyTaskToSession(c, task)

	session := scene.GetSession(c)
	if session == nil {
		session = &scene.Session{}
	}
	session.ExperimentID = &experimentID
	session.Experiment = experiment.Name
	session.ExperimentSlug = experiment.Slug
	scene.SetSession(c, session)
}

// bindSessionListHint binds the agent from the studio agent hint when the main session is empty
// (e.g. after [scene.ClearSession] on a workspace page).
func (s *Server) bindSessionListHint(c *gin.Context) {
	session := scene.GetSession(c)
	if session != nil && session.AgentID != nil {
		return
	}
	id, err := scene.GetStudioAgentHint(c)
	if err != nil {
		return
	}
	s.bindSessionAgent(c, id)
}
