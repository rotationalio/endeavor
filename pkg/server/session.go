package server

import (
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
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

		if agent, err = s.store.GetAgent(c.Request.Context(), agentID); err != nil {
			log.Warn().Err(err).Msg("could not retrieve agent for session")
			return
		}

		// TODO: set user specific task pins
		session.Agent = agent.Name
		session.AgentSlug = agent.Slug
		scene.SetSession(c, session)
	}

	scene.SetSessionCookie(c, session, s.conf.CookieDomain())
}
