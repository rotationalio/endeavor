package scene

import (
	"github.com/gin-gonic/gin"
	"go.rtnl.ai/ulid"
)

// StudioAgentHintCookie is a long-lived, non-auth hint so list routes (/tasks, /experiments,
// /test-cases) can recover agent context when the main session was cleared (e.g. on workspace
// pages) but the user was recently in the studio. It is not cleared with [ClearSession].
const StudioAgentHintCookie = "studio_agent_hint"

// SetStudioAgentHint is invoked when a studio request binds an agent. The hint lets list pages
// recover the agent after [ClearSession] on the workspace.
func SetStudioAgentHint(c *gin.Context, agentID ulid.ULID) {
	c.SetCookie(StudioAgentHintCookie, agentID.String(), SessionTTL, SessionPath, getSessionDomain(c), false, false)
}

// GetStudioAgentHint returns the hinted agent id, if any. Missing or malformed cookies return an error.
func GetStudioAgentHint(c *gin.Context) (ulid.ULID, error) {
	v, err := c.Cookie(StudioAgentHintCookie)
	if err != nil || v == "" {
		return ulid.ULID{}, err
	}
	return ulid.Parse(v)
}
