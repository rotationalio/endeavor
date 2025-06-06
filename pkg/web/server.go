package web

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/rotationalio/endeavor/pkg/store"
	"github.com/rotationalio/endeavor/pkg/tasks"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog/log"
)

// A Server that implements the Endeavor interface
type Server struct {
	sync.RWMutex
	conf      config.Config
	store     store.Store
	srv       *http.Server
	router    *gin.Engine
	tasks     tasks.AsyncTaskClient
	stopTasks chan struct{}
	url       *url.URL
	started   time.Time
	healthy   bool
	ready     bool
}

// Serve the compliance and administrative user interfaces in its own go routine.
func (s *Server) Serve(errc chan<- error) (err error) {
	if !s.conf.Web.Enabled {
		log.Warn().Bool("enabled", s.conf.Web.Enabled).Msg("web API and UI are not enabled")
		return nil
	}

	// Create a socket to listen on and infer the final URL.
	// NOTE: if the bindaddr is 127.0.0.1:0 for testing, a random port will be assigned,
	// manually creating the listener will allow us to determine which port.
	// When we start listening all incoming requests will be buffered until the server
	// actually starts up in its own go routine below.
	var sock net.Listener
	if sock, err = net.Listen("tcp", s.srv.Addr); err != nil {
		return fmt.Errorf("could not listen on bind addr %s: %s", s.srv.Addr, err)
	}

	s.setURL(sock.Addr())
	s.SetStatus(true, true)
	s.started = time.Now()

	// Start the async task manager
	s.RunTaskManager(s.stopTasks)

	// Listen for HTTP requests and handle them.
	go func() {
		// Make sure we don't use the external err to avoid data races.
		if serr := s.serve(sock); !errors.Is(serr, http.ErrServerClosed) {
			errc <- serr
		}

		s.StopTaskManager()
	}()

	log.Info().
		Str("url", s.URL()).
		Msg("endeavor server started")
	return nil
}

func (s *Server) StopTaskManager() {
	if s.stopTasks != nil {
		close(s.stopTasks)
		s.stopTasks = nil
	}
}

func (s *Server) ResetTaskManager() {
	if s.conf.Mode == gin.TestMode {
		if s.stopTasks != nil {
			close(s.stopTasks)
		}
		s.stopTasks = make(chan struct{})
	} else {
		log.Fatal().Msg("cannot reset task manager in non-test mode")
	}
}

// ServeTLS if a tls configuration is provided, otherwise Serve.
func (s *Server) serve(sock net.Listener) error {
	if s.srv.TLSConfig != nil {
		return s.srv.ServeTLS(sock, "", "")
	}
	return s.srv.Serve(sock)
}

// Shutdown the web server gracefully.
func (s *Server) Shutdown() (err error) {
	log.Info().Msg("gracefully shutting down the endeavor server")
	s.SetStatus(false, false)

	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	s.srv.SetKeepAlivesEnabled(false)
	if err = s.srv.Shutdown(ctx); err != nil {
		return err
	}

	return nil
}

// SetStatus sets the health and ready status on the server, modifying the behavior of
// the kubernetes probe responses.
func (s *Server) SetStatus(health, ready bool) {
	s.Lock()
	s.healthy = health
	s.ready = ready
	s.Unlock()
	log.Debug().Bool("health", health).Bool("ready", ready).Msg("server status set")
}

// URL returns the endpoint of the server as determined by the configuration and the
// socket address and port (if specified).
func (s *Server) URL() string {
	s.RLock()
	defer s.RUnlock()
	return s.url.String()
}

func (s *Server) setURL(addr net.Addr) {
	s.Lock()
	defer s.Unlock()

	s.url = &url.URL{
		Scheme: "http",
		Host:   addr.String(),
	}

	if s.srv.TLSConfig != nil {
		s.url.Scheme = "https"
	}

	if tcp, ok := addr.(*net.TCPAddr); ok && tcp.IP.IsUnspecified() {
		s.url.Host = fmt.Sprintf("127.0.0.1:%d", tcp.Port)
	}
}
