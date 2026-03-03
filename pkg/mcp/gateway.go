package mcp

import (
	"sync"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
)

var (
	gw          *Gateway
	initonce    sync.Once
	refreshonce sync.Once
	shutdownMu  sync.Mutex
)

// Handles the context, pagination, conversion of Endeavor datatypes to and from
// MCP SDK datatypes, connections, logging, error handling, retries, and backoff.
type Gateway struct {
	config   config.MCPConfig
	store    store.Store
	queue    *radish.TaskManager
	client   *mcpsdk.Client
	sessions sessionCache
}

// FIXME: this is temporary as an example, and we'll remove the sessions cache from here and just have a "new client" function that creates a new client session for the given integration ID
// GetOrCreateSession returns the MCP client session for the given integration ID,
// creating it if necessary. Returns an error if the MCP gateway has not been
// initialized (Initialize has not been called).
func GetOrCreateSession(integrationID ulid.ULID) (*mcpsdk.ClientSession, error) {
	if gw == nil {
		return nil, errors.ErrMCPNotInitialized
	}
	return gw.sessions.GetOrCreate(integrationID)
}

// Initializes the mcp package. Is a no-op if called more than one time.
func Initialize(store store.Store, queue *radish.TaskManager, config config.MCPConfig) {
	initonce.Do(func() {
		gw = &Gateway{
			config: config,
			store:  store,
			queue:  queue,
			client: newClient(),
		}
		gw.sessions.Initialize()
	})
}

// Starts the mcp gateway; is a no-op if run more than one time. Must be run
// after the store and queue are healthy and connected.
func Start() {
	refreshonce.Do(func() {
		// Queue the refresh controller task without a delay to run a refresh
		// cycle immediately
		if err := gw.queue.Queue(
			&RefreshControllerTask{
				store:  gw.store,
				queue:  gw.queue,
				config: gw.config,
			},
			radish.WithRetries(3),
			radish.WithBackOff(backoff.NewExponentialBackOff()),
		); err != nil {
			panic(err) // could not queue important refresh task
		}
	})
}

// Shutdown the mcp package [Gateway] gracefully. Is a no-op if called more than
// one time.
func Shutdown() {
	shutdownMu.Lock()
	defer shutdownMu.Unlock()
	if gw != nil {
		gw.sessions.CloseAll()
		gw = nil
	}
}

// ############################################################################
// Session Cache
// ############################################################################

// FIXME: all of this will be removed in favor of the clients package and the GetOrCreate function
// Stores client sessions in a concurrency-safe fashion using a mutex with the
// key being the [models.Integration] ID that the session is connected to.
type sessionCache struct {
	sync.RWMutex

	// Integration ID to session map
	// Key is [models.Integration.ID]
	sessions map[ulid.ULID]*mcpsdk.ClientSession

	// Session ID to Integration ID map (for reverse lookups)
	// Key is the string from the [mcpsdk.ClientSession] ID() function call
	reverse map[string]ulid.ULID
}

// Initializes the [sessionCache].
func (s *sessionCache) Initialize() {
	s.sessions = make(map[ulid.ULID]*mcpsdk.ClientSession)
	s.reverse = make(map[string]ulid.ULID)
}

// Retrieves the session associated with the given [ulid.ULID], creating a new
// session if necessary.
func (s *sessionCache) GetOrCreate(id ulid.ULID) (session *mcpsdk.ClientSession, err error) {
	var ok bool

	// Aquire read lock and check for session
	s.RLock()
	if session, ok = s.sessions[id]; ok {
		s.RUnlock()
		return session, nil
	}

	// Aquire write lock and check for session again (double checked locking)
	s.RUnlock()
	s.Lock()
	defer s.Unlock()
	if session, ok = s.sessions[id]; ok {
		return session, nil
	}

	// Create a new session and store it
	if session, err = newSession(id); err != nil {
		return nil, err
	}
	s.sessions[id] = session

	// Store the reverse entry if the session has an ID
	if sid := session.ID(); sid != "" {
		s.reverse[sid] = id
	}

	return session, nil
}

// Retrieves the session associated with the given [ulid.ULID], or nil if there
// is no session associated with that ID.
func (s *sessionCache) Get(id ulid.ULID) *mcpsdk.ClientSession {
	s.RLock()
	if session, ok := s.sessions[id]; ok {
		s.RUnlock()
		return session
	}
	return nil
}

// Deletes a session from the cache.
func (s *sessionCache) Delete(id ulid.ULID) {
	s.Lock()
	defer s.Unlock()

	// Delete the reverse entry if it exists
	if session, ok := s.sessions[id]; ok && session.ID() != "" {
		delete(s.reverse, session.ID())
	}

	// Delete the session (no-op if not exists)
	delete(s.sessions, id)
}

// Returns the [ulid.ULID] key for a given session ID, or returns nil if there
// is no reverse entry.
func (s *sessionCache) ReverseLookup(sid string) *ulid.ULID {
	s.RLock()
	defer s.RUnlock()
	if id, ok := s.reverse[sid]; ok {
		return &id
	}
	return nil
}

// Closes and deletes all sessions that are currently connected.
func (s *sessionCache) CloseAll() {
	s.Lock()
	defer s.Unlock()
	for id, session := range s.sessions {
		closeSessionWithStatusUpdate(id, session)
		delete(s.sessions, id)
		delete(s.reverse, session.ID())
	}
}
