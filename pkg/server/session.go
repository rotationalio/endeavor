package server

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/rlog"
)

// AgentSession ensures that the session is set correctly for the specified agent ID.
// If the session is not set, then it performs database queries to resolve the session,
// otherwise it uses the values specified in the cookie.
func (s *Server) AgentSession(c *gin.Context, agentID ulid.ULID) {
	session := scene.GetSession(c)
	if session == nil {
		session = &scene.Session{}
	}

	if session.AgentID == nil || *session.AgentID != agentID {
		session.AgentID = &agentID

		var (
			err   error
			agent *models.Agent
		)

		if agent, err = s.store.RetrieveAgent(c.Request.Context(), agentID); err != nil {
			rlog.WarnAttrs(c.Request.Context(), "could not retrieve agent for session", slog.Any("err", err))
			return
		}

		// TODO: set user specific task pins
		session.Agent = agent.Name
		session.AgentSlug = agent.Slug
	}

	scene.SetSession(c, session)
}

// Update the agent session when the name or slug changes.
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

// Switch the current task on the session to the specified task ID.
func (s *Server) SetSessionTask(c *gin.Context, taskID ulid.ULID) {
	session := scene.GetSession(c)
	if session == nil {
		session = &scene.Session{}
	}

	if session.TaskID == nil || *session.TaskID != taskID {
		session.TaskID = &taskID

		var (
			err  error
			task *models.Task
		)

		if task, err = s.store.RetrieveTask(c.Request.Context(), taskID); err != nil {
			rlog.WarnAttrs(c.Request.Context(), "could not retrieve task for session", slog.Any("err", err))
			return
		}

		session.Task = task.Name
		session.TaskSlug = task.Slug
		session.InputType = task.InputType.String()
	}

	scene.SetSession(c, session)
}

// Switch the current experiment on the session to the specified experiment ID.
func (s *Server) SetSessionExperiment(c *gin.Context, experimentID ulid.ULID) {
	session := scene.GetSession(c)
	if session == nil {
		session = &scene.Session{}
	}

	if session.ExperimentID == nil || *session.ExperimentID != experimentID {
		session.ExperimentID = &experimentID

		var (
			err        error
			experiment *models.Experiment
		)

		if experiment, err = s.store.RetrieveExperiment(c.Request.Context(), experimentID); err != nil {
			rlog.WarnAttrs(c.Request.Context(), "could not retrieve experiment for session", slog.Any("err", err))
			return
		}

		session.Experiment = experiment.Name
		session.ExperimentSlug = experiment.Slug
	}

	scene.SetSession(c, session)
}
