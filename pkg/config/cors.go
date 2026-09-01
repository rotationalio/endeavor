package config

import (
	"time"

	"github.com/gin-contrib/cors"
	"go.rtnl.ai/endeavor/pkg/web/htmx"
)

func (c Config) CORS() cors.Config {
	// Create a CORS config with the configured allowed origins.
	return cors.Config{
		AllowOrigins:           c.AllowOrigins,
		AllowMethods:           []string{"GET", "HEAD", "POST", "OPTIONS"},
		AllowHeaders:           []string{"Origin", "Content-Length", "Content-Type", "Authorization", "X-Endeavor-CSRF-Token"},
		ExposeHeaders:          []string{"Content-Length", "Access-Control-Allow-Origin", htmx.HXTrigger},
		AllowCredentials:       true,
		AllowWildcard:          false,
		AllowBrowserExtensions: false,
		AllowWebSockets:        false,
		AllowPrivateNetwork:    false,
		MaxAge:                 12 * time.Hour,
	}
}
