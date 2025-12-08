package mcp

import (
	"sync"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/radish"
)

var (
	gw         *Gateway
	gwonce     sync.Once
	shutdownMu sync.Mutex
)

// Handles the context, pagination, conversion of Endeavor datatypes to and from
// MCP SDK datatypes, connections, logging, error handling, retries, and backoff.
type Gateway struct {
	store    store.Store
	queue    *radish.TaskManager
	client   *mcpsdk.Client
	sessions sessionCache
}

// Initializes the mcp package. Is a no-op if called more than one time.
func Initialize(store store.Store, queue *radish.TaskManager) {
	gwonce.Do(func() {
		gw = &Gateway{
			store:  store,
			queue:  queue,
			client: newClient(),
		}
		gw.sessions.Initialize()
		//TODO: queue a single refresh task here (another PR)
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
		session.Close()
		delete(s.sessions, id)
		delete(s.reverse, session.ID())
	}
}
