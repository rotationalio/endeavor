package server

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"go.rtnl.ai/endeavor/pkg"
	"go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/blobs"
	"go.rtnl.ai/endeavor/pkg/catalog"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/compass"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/daikon"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/gyro"
	"go.rtnl.ai/endeavor/pkg/internal/beacon"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/oauth"
	"go.rtnl.ai/endeavor/pkg/server/endpoints"
	mcpserver "go.rtnl.ai/endeavor/pkg/server/mcp"
	mediaserve "go.rtnl.ai/endeavor/pkg/server/media"
	"go.rtnl.ai/endeavor/pkg/store"
	mcpstore "go.rtnl.ai/endeavor/pkg/store/mcp/adapter"
	oauthstore "go.rtnl.ai/endeavor/pkg/store/oauth/adapter"
	"go.rtnl.ai/endeavor/pkg/telemetry"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/endeavor/pkg/web/scene"
	"go.rtnl.ai/gimlet/auth/quarterdeck"

	"go.rtnl.ai/x/probez"
	"go.rtnl.ai/x/rlog"
)

const (
	ServiceName = pkg.Name
)

var (
	// tracer creates handler and helper spans for the HTTP server.
	tracer = otel.Tracer("go.rtnl.ai/endeavor/server")
)

// A Server that implements the Endeavor interface
type Server struct {
	sync.RWMutex
	probez.Handler
	auth        *quarterdeck.Quarterdeck
	authHandler gin.HandlerFunc
	blobs       blobs.Store
	compass     compass.Client
	refine      *compass.RefineClient
	conf        config.Config

	errc    chan error
	router  *gin.Engine
	srv     *http.Server
	started time.Time
	store   *store.Store
	oauth   OAuthManager
	url     *url.URL
}

// Create a new web server that serves the Endeavor API and UI.
func New() (s *Server, err error) {
	// Setup telemetry (also initializes logging, root handler, and log level from config).
	if err = telemetry.Setup(context.Background()); err != nil {
		return nil, err
	}
	_, _, endSpan := teltrace.StartSpan(context.Background(), tracer, "server.init")
	defer func() {
		endSpan("server initialized", err)
	}()

	// Create a new server instance.
	s = &Server{errc: make(chan error, 1)}

	// Load the configuration from the environment.
	if s.conf, err = config.Get(); err != nil {
		return nil, err
	}

	// Set the public origin URL for API responses.
	if err = api.SetOrigin(s.conf.Origin); err != nil {
		return nil, fmt.Errorf("api init: %w", err)
	}

	// Connect to the configured database store.
	if s.store, err = store.Open(s.conf.DatabaseURL); err != nil {
		return nil, err
	}

	// Initialize inbound MCP tools.
	if err = mcpserver.Init(s.store); err != nil {
		return nil, fmt.Errorf("mcp server init: %w", err)
	}

	// Initialize the Purser's coffer secret store when coffer is enabled. Tests that
	// do not exercise coffer leave [config.CofferConfig.Enabled] false (the default in
	// [conftest.Unmarked]) so [server.New] succeeds against a fresh mock store.
	if s.conf.Coffer.Enabled {
		if err = coffer.Init(context.Background(), s.store, s.conf.Coffer); err != nil {
			return nil, fmt.Errorf("coffer init: %w", err)
		}
	} else {
		rlog.Warn("coffer is disabled")
	}
	config.WipeCofferKeys(&s.conf) // always wipe keys

	// Connect to the configured blob store.
	if s.blobs, err = blobs.Open(s.conf.Blobs); err != nil {
		return nil, err
	}

	// Create the compass client
	if s.compass, err = compass.New(s.conf.Compass.Base, compass.WithBackoff(s.conf.Compass.Backoff), compass.WithMaxRetries(s.conf.Compass.MaxRetries)); err != nil {
		return nil, err
	}

	// Create the refine client if the refinement releases are configured.
	if s.conf.Refine.Enabled() {
		r := s.conf.Refine
		if s.refine, err = compass.NewRefineClient(r.URL, r.AuthURL, r.ClientID, r.ClientSecret, s.conf.Compass.Timeout); err != nil {
			return nil, err
		}
		if r.AccessToken != "" {
			s.refine.WithUserTokens(r.AccessToken, r.RefreshToken)
		}

		// The Compass user reviews experiments when it is invited, so it must exist.
		if s.judgeEnabled() {
			if err = s.ensureCompassUser(context.Background()); err != nil {
				return nil, fmt.Errorf("compass user init: %w", err)
			}
		}
	}

	// Initialize the claims issuer for JWT tokens.
	if s.auth, err = quarterdeck.New(s.conf.Auth.ConfigURL(), s.conf.Auth.Audience, s.conf.Auth.Options()...); err != nil {
		return nil, err
	}

	// Initialize the background task queue. Production uses the store connection;
	// tests fall back to the unmanaged config when the store has no SQLDB.
	daikonCfg := s.conf.Daikon
	if conn, sqlErr := s.store.SQLDB(); sqlErr == nil {
		daikonCfg.ManagedDB = true
		daikonCfg.Conn = conn
	} else if !errors.Is(sqlErr, errors.ErrNotImplemented) {
		return nil, fmt.Errorf("daikon init: %w", sqlErr)
	}
	if err = daikon.Init(daikonCfg); err != nil {
		return nil, fmt.Errorf("daikon init: %w", err)
	}

	// Initialize OAuth
	if err = oauth.Initialize(oauthstore.New(s.store), s.conf.Origin); err != nil {
		return nil, fmt.Errorf("oauth init: %w", err)
	}
	manager, err := oauth.Must()
	if err != nil {
		return nil, fmt.Errorf("oauth manager: %w", err)
	}
	s.oauth = manager

	// Initialize catalog sync workers
	if err = catalog.Initialize(s.store); err != nil {
		return nil, fmt.Errorf("catalog init: %w", err)
	}

	// Initialize MCP storage and the tool service
	mcpStorage := mcpstore.New(s.store)
	if err = mcp.Initialize(mcpStorage, manager); err != nil {
		return nil, fmt.Errorf("mcp init: %w", err)
	}
	toolClients, err := mcpstore.NewToolClients(mcpStorage, manager)
	if err != nil {
		return nil, fmt.Errorf("mcp tool clients: %w", err)
	}
	toolService, err := mcp.NewToolService(mcpStorage, toolClients)
	if err != nil {
		return nil, fmt.Errorf("mcp tool service: %w", err)
	}

	// Initialize Gyro
	if err = gyro.Init(s.store, s.blobs, gyro.MCPDependencies{
		Selections: mcpStorage,
		Tools:      toolService,
		Usage:      mcpStorage,
	}); err != nil {
		return nil, fmt.Errorf("gyro init: %w", err)
	}

	// Initialize Beacon (after Gyro so the handler is initialized)
	if err = beacon.Initialize(s.publishHorizonLoaderRoutes); err != nil {
		return nil, fmt.Errorf("beacon init: %w", err)
	}

	// Configure the gin router if enabled
	gin.SetMode(s.conf.Mode)
	s.router = gin.New()
	s.router.RedirectTrailingSlash = true
	s.router.RedirectFixedPath = false
	s.router.HandleMethodNotAllowed = true
	s.router.ForwardedByClientIP = true
	s.router.UseRawPath = false
	s.router.UnescapePathValues = true

	// Initialize the mediaserve subsystem before routes are registered.
	mediaserve.Init(s.conf.Origin, s.store, s.blobs)

	// Horizon task URLs are built from the public origin plus the /api prefix.
	if err = endpoints.SetBaseURL(s.conf.Origin + "/api"); err != nil {
		return nil, fmt.Errorf("horizon endpoints: %w", err)
	}

	if err = s.setupRoutes(); err != nil {
		return nil, err
	}

	// Mount MCP handlers after the main router's authentication middleware is
	// ready.
	if err = mcpserver.Start(s.router, s.authHandler); err != nil {
		return nil, fmt.Errorf("mcp server routes: %w", err)
	}

	// Register the static wildcard routes; task definitions load at startup.
	if err = s.registerHorizonRoutes(); err != nil {
		return nil, err
	}

	// Create the http server if enabled
	s.srv = &http.Server{
		Addr:              s.conf.BindAddr,
		Handler:           s.router,
		ErrorLog:          nil,
		ReadHeaderTimeout: s.conf.ReadHeaderTimeout,
		WriteTimeout:      s.conf.WriteTimeout,
		IdleTimeout:       s.conf.IdleTimeout,
	}

	// Configure the HTML template data
	scene.Configure(s.conf)

	// After rlog.Fatal, run graceful shutdown then exit.
	// NOTE: this is done after the server is fully initialized.
	rlog.SetFatalHook(func() {
		if err := s.Shutdown(); err != nil {
			rlog.ErrorAttrs(context.Background(), "error(s) during fatal shutdown of endeavor server", slog.Any("err", err))
		}
		os.Exit(1)
	})

	return s, nil
}

// loadHorizonRoutes prepares Compass and deployed-release tasks before serving HTTP.
func (s *Server) loadHorizonRoutes(ctx context.Context) error {
	if s.conf.Tasks.EnableLoader {
		loadCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		archive, err := beacon.EnsureTaskArchive(loadCtx)
		cancel()
		if err != nil {
			return errors.Join(err, errors.New("task archive bootstrap failed"))
		}
		if err := s.publishHorizonLoaderRoutes(archive); err != nil {
			return err
		}
	}

	if err := s.registerDeployedReleaseRoutes(ctx); err != nil {
		return fmt.Errorf("restore deployed Horizon routes: %w", err)
	}
	return nil
}

// Serve the compliance and administrative user interfaces in its own go routine.
func (s *Server) Serve() (err error) {
	ctx, _, endSpan := teltrace.StartSpan(context.Background(), tracer, "server.start")
	defer func() {
		endSpan("server started", err)
	}()

	// Load Horizon task routes.
	if err = s.loadHorizonRoutes(ctx); err != nil {
		return fmt.Errorf("load Horizon task routes: %w", err)
	}

	// Catch OS signals for graceful shutdowns
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-quit
		s.errc <- s.Shutdown()
	}()

	// Create a socket to listen on and infer the final URL.
	// NOTE: if the bindaddr is 127.0.0.1:0 for testing, a random port will be assigned,
	// manually creating the listener will allow us to determine which port.
	// When we start listening all incoming requests will be buffered until the server
	// actually starts up in its own go routine below.
	var sock net.Listener
	if sock, err = net.Listen("tcp", s.srv.Addr); err != nil {
		return fmt.Errorf("could not listen on bind addr %s: %s", s.srv.Addr, err)
	}

	// At this point the server is live and healthy, but is not ready.
	s.setURL(sock.Addr())
	s.started = time.Now()
	s.Healthy()

	// Listen for HTTP requests and handle them (liveness requests in particular)
	go func() {
		// Stop the task runner in this go routine because if it is part of shutdown,
		// then the server will exit before all tasks have been completed.
		defer s.StopTasksTestMode()

		// Make sure we don't use the external err to avoid data races.
		if serr := s.serve(sock); !errors.Is(serr, http.ErrServerClosed) {
			s.errc <- serr
		}
	}()

	// Start the task queue.
	if err = daikon.Start(); err != nil {
		return err
	}

	// Start the MCP gateway now that the task queue has been started
	mcp.Start()

	// Start catalog sync controller when enabled
	catalog.Start()

	// Start Horizon task archive refresh after the task queue is running.
	if err = beacon.Start(ctx); err != nil {
		return err
	}

	// Wait for Quarterdeck to start
	if s.conf.Mode != gin.TestMode {
		if err = s.WaitForReady(ctx); err != nil {
			return err
		}
	}

	// Sync the JWKS data now that Quarterdeck is up
	if err = s.auth.Sync(); err != nil {
		return err
	}

	// Run the background JWKS synchronization routine
	s.auth.Run()

	// Now the server is live and ready
	s.Ready()

	rlog.InfoAttrs(context.Background(), "endeavor server started",
		slog.String("url", s.URL().String()),
		slog.Bool("maintenance", s.conf.Maintenance),
		slog.String("version", pkg.Version(false)),
	)
	return <-s.errc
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
	spanCtx, _, endSpan := teltrace.StartSpan(context.Background(), tracer, "server.stop")
	defer func() {
		endSpan("server stopped", err)
	}()

	rlog.Info("gracefully shutting down the endeavor server")
	s.NotReady()
	defer s.Unhealthy()

	ctx, cancel := context.WithTimeout(spanCtx, s.conf.ShutdownTimeout)
	defer cancel()

	// Shut down the server
	s.srv.SetKeepAlivesEnabled(false)
	if serr := s.srv.Shutdown(ctx); serr != nil {
		err = errors.Join(err, fmt.Errorf("could not shutdown the server: %w", serr))
	}

	// Stop background workers before shutting down the resources they use.
	daikon.Shutdown()

	// Clear Gyro after its workers have stopped and reset task registration for a
	// subsequent server initialization.
	gyro.Shutdown()

	// Shutdown MCP subsystems after the task queue has stopped.
	mcpserver.Shutdown()
	mcp.Shutdown()

	// Shutdown OAuth after MCP no longer needs its FlowManager.
	oauth.Shutdown()

	// Shutdown the Beacon subsystem after the task queue has stopped.
	beacon.Shutdown()

	// Shutdown the blob store
	if serr := s.blobs.Close(); serr != nil {
		err = errors.Join(err, fmt.Errorf("could not shutdown blob store: %w", serr))
	}

	// Shutdown the database store
	if s.store != nil {
		if serr := s.store.Close(); serr != nil {
			err = errors.Join(err, fmt.Errorf("could not shutdown store: %w", serr))
		}
	}

	// log the shutdown just before we shutdown telemetry
	rlog.DebugAttrs(context.Background(), "endeavor server shutdown", slog.Any("err", err))

	if serr := telemetry.Shutdown(ctx); serr != nil {
		err = errors.Join(err, fmt.Errorf("could not shutdown telemetry: %w", serr))
	}

	return err
}

// URL returns the endpoint of the server as determined by the configuration and the
// socket address and port (if specified).
func (s *Server) URL() *url.URL {
	s.RLock()
	defer s.RUnlock()
	u := *s.url
	return &u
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

// StopTasksTestMode halts the background task queue when running in test mode.
// Production shutdown drains tasks via [Server.Shutdown]; this is a no-op outside
// test mode but is still called from [Server.Serve]'s defer block so it must live
// in production code.
func (s *Server) StopTasksTestMode() {
	if s.conf.Mode == gin.TestMode {
		daikon.Shutdown()
	}
}

//============================================================================
// Service Helpers
//============================================================================

// newSpan starts a child span under the request trace with semconv user attributes,
// the matched HTTP route (when known), and any extra attributes. The caller must invoke
// spanEnd from defer with a short human-readable success phrase when err is nil (for example
// "listed agents", "retrieved task") so OK status matches go.rtnl.ai/endeavor/pkg/telemetry/tracing.StartSpan;
// the returned trace.Span (often bound as span) remains available for mid-handler attributes.
func newSpan(c *gin.Context, name string, attributes ...attribute.KeyValue) (context.Context, trace.Span, teltrace.SpanEnd) {
	userAttrs := telemetry.UserAttributes(c)
	routeAttrs := teltrace.HTTPHandlerSpanAttrs(c)
	merged := make([]attribute.KeyValue, 0, len(userAttrs)+len(routeAttrs)+len(attributes))
	merged = append(merged, userAttrs...)
	merged = append(merged, routeAttrs...)
	merged = append(merged, attributes...)
	return teltrace.StartSpan(c.Request.Context(), tracer, name, trace.WithAttributes(merged...))
}
