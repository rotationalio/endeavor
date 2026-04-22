package scene

import (
	"github.com/gin-gonic/gin"
	"go.rtnl.ai/ulid"
)

// Session holds user-specific information for a single session of the web application
// and is generally stored as a base64 encoded JSON blob inside of a cookie. The session
// data is used to prevent extraneous database lookups when rendering server-side
// templates for common views such as names or titles or sidebar pins. For studio
// HTML, handlers set it with [server.BindStudioSession] and the [server.StudioView]
// helpers.
//
// NOTE: session contains data that does not need to be secured and is accessible via
// Javascript. It should not contain any sensitive information.
type Session struct {
	AgentID        *ulid.ULID       `json:"agent_id,omitempty"`        // The agent ID of the current view
	AgentSlug      string           `json:"agent_slug,omitempty"`      // The agent slug of the current view
	Agent          string           `json:"agent,omitempty"`           // The agent name of the current view
	TaskID         *ulid.ULID       `json:"task_id,omitempty"`         // The task ID of the current view
	TaskSlug       string           `json:"task_slug,omitempty"`       // The task slug of the current view
	InputType      string           `json:"input_type,omitempty"`      // The input type of the current view
	Task           string           `json:"task,omitempty"`            // The task name of the current view
	ExperimentID   *ulid.ULID       `json:"experiment_id,omitempty"`   // The experiment ID of the current view
	ExperimentSlug string           `json:"experiment_slug,omitempty"` // The experiment slug of the current view
	Experiment     string           `json:"experiment,omitempty"`      // The experiment name of the current view
	Pins           map[string][]Pin `json:"pins,omitempty"`            // Pinned items for quick access in the sidebar
}

type Pin struct {
	Href  string `json:"href,omitempty"`
	Title string `json:"title,omitempty"`
}

// ############################################################################
// Public Session API
// ############################################################################

// Returns the session from the context.
func GetSession(c *gin.Context) *Session {
	if val, ok := c.Get(SessionCookie); ok {
		if val != nil {
			if session, ok := val.(*Session); ok {
				return session
			}
		}
	}
	return nil
}

// Sets the session properly on both the context and the user's cookie.
func SetSession(c *gin.Context, session *Session) {
	c.Set(SessionCookie, session)
	setSessionCookie(c, session, getSessionDomain(c))
}

// ClearSession removes the session from the context and clears the session cookie.
// The studio agent hint ([StudioAgentHintCookie]) is not cleared; see [SetStudioAgentHint].
func ClearSession(c *gin.Context) {
	c.Set(SessionCookie, nil)
	clearSessionCookie(c, getSessionDomain(c))
}
