package server

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"go.rtnl.ai/endeavor/pkg"
	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/gimlet/logger"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/probez"
	"go.rtnl.ai/x/rlog"
)

//===========================================================================
// Probe Handlers
//===========================================================================

const (
	serverStatusOK          = "ok"
	serverStatusNotReady    = "not ready"
	serverStatusUnhealthy   = "unhealthy"
	serverStatusMaintenance = "maintenance"
)

// Status returns the status of the server.
func (s *Server) Status(c *gin.Context) {
	// Reduce logging verbosity for the status endpoint
	c.Set(logger.LogLevelKey, slog.LevelDebug)

	healthy := s.IsHealthy()
	ready := s.IsReady()

	var state string
	switch {
	case healthy && ready:
		state = serverStatusOK
	case healthy && !ready:
		state = serverStatusNotReady
	case !healthy:
		state = serverStatusUnhealthy
	}

	c.JSON(http.StatusOK, &api.StatusReply{
		Status:  state,
		Version: pkg.Version(false),
		Uptime:  time.Since(s.started).String(),
	})
}

//===========================================================================
// Readiness Checks
//===========================================================================

// Wait for ready polls the Quarterdeck (and eventually HonuDB) readyz endpoint until it
// responds with an 200, retrying with exponential backoff or until the context deadline
// is expired. If the user does not supply a context with a deadline, then a default
// deadline of 5 minutes is used so that this method does not block indefinitely.
// If the external services are ready (e.g. responds to a status request) then no error
// is returned, otherwise an error is returned on timeout.
//
// NOTE: if external services return 503 Service Unavailable because of maintenance
// mode, this method will continue to wait until the deadline for the service to exit
// from maintenance mode and be ready again.
func (s *Server) WaitForReady(ctx context.Context) (err error) {
	// Compute the URLs for readyz endpoint(s)
	// TODO: add HonuDB endpoint here
	urls := []string{
		s.conf.Auth.ProbeURL(),
	}

	// Create http requests to execute against the URLs
	reqs := make([]*http.Request, len(urls))
	for i, url := range urls {
		if reqs[i], err = probez.NewRequest(ctx, url); err != nil {
			return err
		}
	}

	// Create a closure to execute probes in parallel and return the status
	checkReady := func() (bool, error) {
		errc := make([]error, len(reqs))

		// In parallel execute probe requests
		var wg sync.WaitGroup
		for i, req := range reqs {
			wg.Add(1)
			go func(req *http.Request, i int) {
				defer wg.Done()
				_, errc[i] = probez.Do(req)
			}(req, i)
		}

		wg.Wait()
		err = errors.Readiness(errc...)
		return err == nil, err
	}

	// Create a notification function to log readiness check failures
	notify := func(err error, delay time.Duration) {
		teltrace.AddSpanEvent(ctx, "server.readiness.retry",
			attrs.Duration("readiness.retry_delay", delay),
		)
		var rerr errors.ReadinessError
		if errors.As(err, &rerr) {
			rlog.WarnAttrs(ctx, "readiness check failed, retrying after delay",
				slog.Duration("delay", delay),
				slog.Any("errors", rerr.Unwrap()),
			)
			return
		}
		rlog.WarnAttrs(ctx, "readiness check failed, retrying after delay",
			slog.Duration("delay", delay),
			slog.Any("err", err),
		)
	}

	if _, err = backoff.Retry(ctx, checkReady, backoff.WithNotify(notify)); err != nil {
		return err
	}
	return nil
}
