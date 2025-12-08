package mcp

import (
	"sync"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/backoff"
	"go.rtnl.ai/x/radish"
)

var (
	gw          Gateway
	initonce    sync.Once
	refreshonce sync.Once
	isShutdown  bool
)

// Handles the context, pagination, conversion of Endeavor datatypes to and from
// MCP SDK datatypes, connections, logging, error handling, retries, and backoff.
type Gateway struct {
	store    store.Store
	queue    *radish.TaskManager
	client   *mcpsdk.Client
	sessions sessionCache
}

// Initializes the mcp package; is a no-op if run more than one time. This
// function will panic if it cannot initialize the [Gateway] properly.
func Initialize(store store.Store, queue *radish.TaskManager) {
	initonce.Do(func() {
		// Initialize the gateway
		gw.store = store
		gw.queue = queue
		gw.client = newClient()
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
				store: gw.store,
				queue: gw.queue,
			},
			radish.WithRetries(3),
			radish.WithBackOff(backoff.NewExponentialBackOff()),
		); err != nil {
			panic(err) // could not queue important refresh task
		}
	})
}

// Shutdown the mcp package [Gateway] gracefully by closing all client sessions.
func Shutdown() {
	isShutdown = true
	for _, id := range gw.sessions.Keys() {
		if session, ok := gw.sessions.Get(id); ok {
			session.Close()
			gw.sessions.Delete(id)
		}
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
}

// Retrieves the session associated with the given [ulid.ULID] and a boolean
// indicating if it exists.
func (s *sessionCache) Get(id ulid.ULID) (session *mcpsdk.ClientSession, ok bool) {
	s.RLock()
	defer s.RUnlock()
	session, ok = s.sessions[id]
	return session, ok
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

// Adds a session to the cache, replacing any session that was already present.
func (s *sessionCache) Put(id ulid.ULID, session *mcpsdk.ClientSession) {
	s.Lock()
	defer s.Unlock()

	// Store the reverse entry if the session has an ID
	if sid := session.ID(); sid != "" {
		s.reverse[sid] = id
	}

	// Store the session
	s.sessions[id] = session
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

// Returns a copy of the current keys for the [sessionCache] as a slice.
func (s *sessionCache) Keys() (keys []ulid.ULID) {
	s.RLock()
	defer s.RUnlock()
	for id := range s.sessions {
		keys = append(keys, id)
	}
	return keys
}
