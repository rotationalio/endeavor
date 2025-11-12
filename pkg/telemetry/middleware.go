package telemetry

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/metric"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

// The minimum interval between emitting user session tracking events.
const userSessionTrackingInterval = 5 * time.Minute

// When a user has not been seen for this period of time or longer, then the
// session telemetry ID will be reset.
const userSessionBreakPeriod = 60 * time.Minute

// Sets telemetry tracking fields on the [scene.Session] and returns it.
func SetSessionTelemetryTracking(c *gin.Context) *scene.Session {
	// Get the session or create a new one
	session := scene.GetSession(c)
	if session == nil {
		session = &scene.Session{}
	}

	// Set a new telemetry id if it is not yet set or it is past the session
	// break period
	if session.TelemetryID == nil || time.Now().After(session.TelemetryTime.Add(userSessionBreakPeriod)) {
		id := ulid.MakeSecure()
		session.TelemetryID = &id
	}

	// Set the telemetry timestamp
	now := time.Now()
	session.TelemetryTime = &now

	// Set the session (also sets the session cookie)
	scene.SetSession(c, session)

	return session
}

// Session telemetry tracking middleware.
func SessionTelemetryTracking(conf config.OTLPConfig) gin.HandlerFunc {
	// If OTLP is disabled, then this middleware should do nothing
	if !conf.Enabled() {
		return func(c *gin.Context) { c.Next() }
	}

	return func(c *gin.Context) {
		var session *scene.Session

		// Determine if we need to increment the user session tracking counter
		doTracking := true // default yes
		if session = scene.GetSession(c); session != nil {
			if session.TelemetryTime != nil {
				// If it is not yet time to increment the user session counter then don't do it
				if time.Now().Before(session.TelemetryTime.Add(userSessionTrackingInterval)) {
					doTracking = false
				}
			}
		}

		if doTracking {
			// Set telemetry tracking fields on the user's session
			session = SetSessionTelemetryTracking(c)

			// Increment the user session counter
			attributes := UserAttributes(c)
			attributes = append(attributes, semconv.SessionID(session.TelemetryID.String()))
			UserSessionCounter.Add(c.Request.Context(), 1, metric.WithAttributes(attributes...))
		}

		c.Next()
	}
}
