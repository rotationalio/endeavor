package web

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rotationalio/endeavor/pkg/config"
	"github.com/rotationalio/endeavor/pkg/store/kv"
	"github.com/rotationalio/endeavor/pkg/store/sql"
	"github.com/rotationalio/endeavor/pkg/tasks"
	"go.rtnl.ai/ulid"
)

// Create a new web server that serves the compliance and admin web user interface.
func New(conf config.Config, store sql.Store, documents kv.Store, tasks tasks.AsyncTaskClient) (s *Server, err error) {
	if err = conf.Web.Validate(); err != nil {
		return nil, err
	}

	s = &Server{
		conf:      conf,
		store:     store,
		documents: documents,
		tasks:     tasks,
	}

	// Configure the gin router if enabled
	s.router = gin.New()
	s.router.RedirectTrailingSlash = true
	s.router.RedirectFixedPath = false
	s.router.HandleMethodNotAllowed = true
	s.router.ForwardedByClientIP = true
	s.router.UseRawPath = false
	s.router.UnescapePathValues = true
	if err = s.setupRoutes(); err != nil {
		return nil, err
	}

	// Create the http server if enabled
	s.srv = &http.Server{
		Addr:              s.conf.Web.BindAddr,
		Handler:           s.router,
		ErrorLog:          nil,
		ReadHeaderTimeout: 20 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	return s, nil
}

// Debug returns a server that uses the specified http server instead of creating one.
// This function is primarily used to create test servers easily.
func Debug(conf config.Config, store sql.Store, documents kv.Store, tasks tasks.AsyncTaskClient, srv *http.Server) (s *Server, err error) {
	if s, err = New(conf, store, documents, tasks); err != nil {
		return nil, err
	}

	// Replace the http server with the one specified
	s.srv = nil
	s.srv = srv
	s.srv.Handler = s.router
	return s, nil
}

// Return an error if the two ULIDs do not match or are null.
func checkULIDMatch(a, b ulid.ULID) error {
	if a.Compare(ulid.Null) == 0 {
		return ErrMissingID
	}

	if a.Compare(b) != 0 {
		return ErrIDMismatch
	}
	return nil
}
