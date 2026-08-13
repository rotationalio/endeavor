package scene

import (
	"encoding/base64"
	"encoding/json"
	"log/slog"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/x/rlog"
)

const (
	SessionCookie       = "session"
	SessionCookieDomain = "sessionDomain"
	SessionPath         = "/"
	SessionTTL          = 172800 // 48h; in seconds
)

// Scene middleware manages the session context across requests by loading the session
// from a cookie and ensuring it is saved as a cookie before the response is sent.
func Middleware(cookieDomain string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var (
			err     error
			session *Session
		)

		// Load the session from the cookie
		if session, err = getSessionCookie(c); err != nil {
			// If the error isn't session not found error, log it.
			if !errors.Is(err, errors.ErrSessionNotFound) {
				rlog.WarnAttrs(c.Request.Context(), "could not retrieve session", slog.Any("err", err))
			}
		}

		// Set the session on the gin Context (will be nil if not found)
		// NOTE: cannot add cookie after request
		c.Set(SessionCookie, session)
		c.Set(SessionCookieDomain, cookieDomain)
		c.Next()
	}
}

// ############################################################################
// Private Session Cookie API
// ############################################################################

// Not for external use; use [GetSession] instead.
func getSessionCookie(c *gin.Context) (session *Session, err error) {
	var value string
	if value, err = c.Cookie(SessionCookie); err != nil || value == "" {
		return nil, errors.ErrSessionNotFound
	}

	var data []byte
	if data, err = base64.URLEncoding.DecodeString(value); err != nil {
		return nil, errors.Fmt("could not decode session cookie: %w", err)
	}

	session = &Session{}
	if err = json.Unmarshal(data, session); err != nil {
		return nil, errors.Fmt("could not unmarshal session cookie: %w", err)
	}

	return session, nil
}

// Not for external use; use [SetSession] instead.
func setSessionCookie(c *gin.Context, session *Session, domain string) {
	var (
		err  error
		data []byte
	)

	if data, err = json.Marshal(session); err != nil {
		rlog.WarnAttrs(c.Request.Context(), "could not serialize session", slog.Any("err", err))
		return
	}

	value := base64.URLEncoding.EncodeToString(data)
	c.SetCookie(SessionCookie, value, SessionTTL, SessionPath, domain, false, false)
}

// Not for external use; use [ClearSession] instead.
func clearSessionCookie(c *gin.Context, domain string) {
	c.SetCookie(SessionCookie, "", -1, SessionPath, domain, false, false)
}

func getSessionDomain(c *gin.Context) string {
	if val, ok := c.Get(SessionCookieDomain); ok {
		if domain, ok := val.(string); ok {
			return domain
		}
	}
	return ""
}
