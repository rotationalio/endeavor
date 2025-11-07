package telemetry

import (
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	semconv "go.opentelemetry.io/otel/semconv/v1.37.0"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/ulid"
)

// Sets telemetry tracking fields on the [scene.Session].
func SetSessionTelemetryTracking(c *gin.Context) {
	// Get the session or create a new one
	session := scene.GetSession(c)
	if session == nil {
		session = &scene.Session{}
	}

	// Only set a new telemetry id if it is not yet set
	if session.TelemetryID == nil {
		id := ulid.MakeSecure()
		session.TelemetryID = &id
	}

	// Set the telemetry timestamp
	now := time.Now()
	session.TelemetryTime = &now

	// Set the session (also sets the session cookie)
	scene.SetSession(c, session)
}

// The interval between emitting user session tracking events.
const userSessionTrackingInterval = 5 * time.Minute

// Session telemetry tracking middleware.
func SessionTelemetryTracking() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Determine if we need to increment the user session tracking counter.
		// If the session telemetry timestamp is within the interval then no
		// further action will occur.
		doTracking := true
		var session *scene.Session
		if session = scene.GetSession(c); session != nil {
			if session.TelemetryTime != nil {
				nextEmitTime := session.TelemetryTime.Add(userSessionTrackingInterval)
				if time.Now().Before(nextEmitTime) {
					doTracking = false
				}
			}
		}

		if doTracking {
			// Set telemetry tracking fields on the user's session
			SetSessionTelemetryTracking(c)

			// Increment the user session counter
			attributes := UserAttributes(c)
			attributes = append(attributes, semconv.SessionID(session.TelemetryID.String()))
			UserSessionCounter.Add(c.Request.Context(), 1, metric.WithAttributeSet(attribute.NewSet(attributes...)))
		}

		c.Next()
	}
}
