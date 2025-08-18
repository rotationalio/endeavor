package scene

import (
	"encoding/base64"
	"encoding/json"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg/errors"
)

const (
	SessionCookie = "session"
	SessionPath   = "/"
	SessionTTL    = 1200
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
		if session, err = GetSessionCookie(c); err != nil {
			// If the error isn't session not found error, log it.
			if !errors.Is(err, errors.ErrSessionNotFound) {
				log.Warn().Err(err).Msg("could not retrieve session")
			}
		}

		// Set the session on the gin Context (will be nil if not found)
		c.Set(SessionCookie, session)
		c.Next()

		// After processing save or clear the session cookie from the request
		if session = GetSession(c); session != nil {
			SetSessionCookie(c, session, cookieDomain)
		} else {
			ClearSessionCookie(c, cookieDomain)
		}
	}
}

func GetSessionCookie(c *gin.Context) (session *Session, err error) {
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

func SetSessionCookie(c *gin.Context, session *Session, domain string) {
	var (
		err  error
		data []byte
	)

	if data, err = json.Marshal(session); err != nil {
		log.Warn().Err(err).Msg("could not serialize session")
		return
	}

	value := base64.URLEncoding.EncodeToString(data)
	c.SetCookie(SessionCookie, value, SessionTTL, SessionPath, domain, false, false)
}

func ClearSessionCookie(c *gin.Context, domain string) {
	c.SetCookie(SessionCookie, "", -1, SessionPath, domain, false, false)
}
