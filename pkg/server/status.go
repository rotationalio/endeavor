package server

import (
	"context"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cenkalti/backoff/v4"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/api/v1"
	"go.rtnl.ai/gimlet/logger"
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
	var state string
	s.RLock()
	switch {
	case s.healthy && s.ready:
		state = serverStatusOK
	case s.healthy && !s.ready:
		state = serverStatusNotReady
	case !s.healthy:
		state = serverStatusUnhealthy
	}
	s.RUnlock()

	c.JSON(http.StatusOK, &api.StatusReply{
		Status:  state,
		Version: pkg.Version(false),
		Uptime:  time.Since(s.started).String(),
	})
}

// Healthz is used to alert k8s to the health/liveness status of the server.
func (s *Server) Healthz(c *gin.Context) {
	s.RLock()
	healthy := s.healthy
	s.RUnlock()

	if !healthy {
		c.Data(http.StatusServiceUnavailable, "text/plain", []byte(serverStatusUnhealthy))
		return
	}

	c.Data(http.StatusOK, "text/plain", []byte(serverStatusOK))
}

// Readyz is used to alert k8s to the readiness status of the server.
func (s *Server) Readyz(c *gin.Context) {
	s.RLock()
	ready := s.ready
	s.RUnlock()

	if !ready {
		c.Data(http.StatusServiceUnavailable, "text/plain", []byte(serverStatusNotReady))
		return
	}

	c.Data(http.StatusOK, "text/plain", []byte(serverStatusOK))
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
func (s *Server) WaitForReady(ctx context.Context) error {
	// If the context does not have a deadline, create with a default deadline.
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, time.Now().Add(5*time.Minute))
		defer cancel()
	}

	// Compute the URLs for readyz endpoint(s)
	// TODO: add HonuDB endpoint here
	probeURLS := []string{
		s.conf.Auth.ProbeURL(),
	}

	// Create a closure to execute probes in parallel and return the status
	checkReady := func() bool {
		var (
			wg    sync.WaitGroup
			ready atomic.Bool
		)

		// Assume ready is true until a probe failure -- a single failure means not ready.
		ready.Store(true)

		// In parallel execute probe requests
		for _, url := range probeURLS {
			wg.Add(1)
			go func(url string) {
				defer wg.Done()
				if err := Probe(ctx, url); err != nil {
					// Handle probe error
					log.Warn().Err(err).Str("url", url).Msg("readiness probe failed")
					ready.Store(false)
				}
			}(url)
		}

		wg.Wait()
		return ready.Load()
	}

	// Create exponential backoff ticker for retries
	ticker := backoff.NewExponentialBackOff()

	// Keep checking readiness until all services report ready or the context expires.
	for {
		if ready := checkReady(); ready {
			// Success! We're ready for requests.
			return nil
		}

		// Warn that we're still waiting to connect
		log.Trace().Msg("waiting for external services to become ready")
		wait := time.After(ticker.NextBackOff())

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-wait:
		}
	}
}

//===========================================================================
// Endeavor Probes
//===========================================================================

const (
	probeAgent   = "Endeavor Readiness Probe/v1"
	accept       = "text/plain"
	acceptLang   = "en-US,en"
	acceptEncode = "gzip, deflate, br"
)

var (
	probeMu     sync.Once
	probeClient *http.Client
)

// Probe returns no error if it gets a 200 response from the URL otherwise it returns an
// HTTP error or a status error if the probe was not successful.
func Probe(ctx context.Context, url string) (err error) {
	probeMu.Do(func() {
		probeClient = &http.Client{
			Transport:     nil,
			CheckRedirect: nil,
			Timeout:       15 * time.Second,
		}
	})

	var req *http.Request
	if req, err = NewProbeRequest(ctx, url); err != nil {
		return err
	}

	var rep *http.Response
	if rep, err = probeClient.Do(req); err != nil {
		return err
	}
	defer rep.Body.Close()

	if rep.StatusCode < 200 || rep.StatusCode >= 300 {
		var body string
		if data, err := io.ReadAll(rep.Body); err != nil {
			body = http.StatusText(rep.StatusCode)
		} else {
			body = string(data)
		}

		err = &api.StatusError{
			StatusCode: rep.StatusCode,
			Reply: api.Reply{
				Success: false,
				Error:   body,
			},
		}
	}
	return nil
}

func NewProbeRequest(ctx context.Context, url string) (req *http.Request, err error) {
	if req, err = http.NewRequestWithContext(ctx, http.MethodGet, url, nil); err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", probeAgent)
	req.Header.Set("Accept", accept)
	req.Header.Set("Accept-Language", acceptLang)
	req.Header.Set("Accept-Encoding", acceptEncode)

	if requestID, _ := logger.RequestID(ctx); requestID != "" {
		req.Header.Set("X-Request-ID", requestID)
	}

	return req, nil
}
