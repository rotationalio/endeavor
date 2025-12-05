package mcp

import (
	"context"
	"sync"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/radish"
)

var (
	gw     Gateway
	gwonce sync.Once
)

// Handles the context, pagination, conversion of Endeavor datatypes to and from
// MCP SDK datatypes, connections, logging, error handling, retries, and backoff.
type Gateway struct {
	client   *mcpsdk.Client
	sessions SessionCache
	store    store.Store
	queue    *radish.TaskManager
}

func Initialize(store store.Store, queue *radish.TaskManager) {
	gwonce.Do(func() {
		// TODO create the single sdk client
		// TODO create the SessionCache
	})
}

// ############################################################################
// Session Cache
// ############################################################################

type SessionCache struct {
	sync.RWMutex
	sessions map[ulid.ULID]*mcpsdk.ClientSession
}

func (s *SessionCache) Get(id ulid.ULID) *mcpsdk.ClientSession {
	s.RLock()
	if session, ok := s.sessions[id]; ok {
		s.RUnlock()
		return session
	}

	s.RLock()
	s.Lock()
	defer s.Unlock()
	if session, ok := s.sessions[id]; ok {
		return session
	}

	ctx := context.Background() //TODO: timeout/retry/etc?
	//TODO transport := nil
	session, _ := gw.client.Connect(ctx, nil, nil) //TODO: transport and error handling
	s.sessions[id] = session
	return session
}

func (s *SessionCache) Put(id ulid.ULID, session *mcpsdk.ClientSession) {
	s.Lock()
	defer s.Unlock()
	s.sessions[id] = session
}

func (s *SessionCache) Delete(id ulid.ULID) {
	s.Lock()
	defer s.Unlock()
	delete(s.sessions, id)
}
