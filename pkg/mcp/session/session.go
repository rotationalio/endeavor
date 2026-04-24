// Package session owns the MCP SDK client session pointer and its mutex so sibling
// packages cannot access the lock or raw session field directly.
//
// Use [RunWithSessionRLock], [RunWithSessionSnapshot], [RunWithSessionExclusive], and
// [SessionIDEquals] with a pointer to the host’s [Session] (for example &client.session).
// [RunWithSessionRLock] and [RunWithSessionSnapshot] report a missing connection with
// [ErrNoLiveSession]; callers may map that to their own sentinel.
package session

import (
	"errors"
	"sync"

	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// ErrNoLiveSession is returned by the read helpers [RunWithSessionRLock] and [RunWithSessionSnapshot]
// when there is no stored [*mcpsdk.ClientSession] (nothing connected yet).
var ErrNoLiveSession = errors.New("session: no live MCP session")

// -----------------------------------------------------------------------------
// Types
// -----------------------------------------------------------------------------

// Session holds the streamable MCP session and coordinates concurrent access.
type Session struct {
	mu sync.RWMutex
	s  *mcpsdk.ClientSession
}

// ExclusiveSession is a short-lived handle valid only during [RunWithSessionExclusive]'s op.
// Do not retain it past op. op must not call [RunWithSessionRLock], [RunWithSessionSnapshot],
// or [RunWithSessionExclusive] on the same [Session] (re-entrant locking would deadlock).
type ExclusiveSession struct {
	session *Session
}

// -----------------------------------------------------------------------------
// ExclusiveSession (callbacks from [RunWithSessionExclusive] only)
// -----------------------------------------------------------------------------

// Session returns the current SDK session (may be nil).
func (e *ExclusiveSession) Session() *mcpsdk.ClientSession {
	if e == nil || e.session == nil {
		return nil
	}
	return e.session.s
}

// SetSession replaces the holder’s SDK session pointer. It does not close the previous session;
// use [ExclusiveSession.CloseAndClear] first when appropriate.
func (e *ExclusiveSession) SetSession(s *mcpsdk.ClientSession) {
	if e == nil || e.session == nil {
		return
	}
	e.session.s = s
}

// CloseAndClear closes the current session, if any, and sets the pointer to nil.
func (e *ExclusiveSession) CloseAndClear() {
	if e == nil || e.session == nil {
		return
	}
	if e.session.s != nil {
		_ = e.session.s.Close()
		e.session.s = nil
	}
}

// -----------------------------------------------------------------------------
// Read paths
// -----------------------------------------------------------------------------

// RunWithSessionRLock runs op while holding a read lock on h’s SDK session pointer.
// If there is no live session, op is not called and the result is (zero T, [ErrNoLiveSession]).
//
// Package-level (not a method) because Go does not allow type parameters on methods.
func RunWithSessionRLock[T any](h *Session, op func(*mcpsdk.ClientSession) (T, error)) (T, error) {
	var zero T
	if h == nil {
		return zero, errors.New("session: nil *Session")
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.s == nil {
		return zero, ErrNoLiveSession
	}
	return op(h.s)
}

// RunWithSessionSnapshot copies the session pointer under read lock, releases the lock,
// then invokes op with that snapshot. op runs without holding the read lock.
// If the snapshot is nil, op is not called and the error is [ErrNoLiveSession] (same as [RunWithSessionRLock]).
func RunWithSessionSnapshot(h *Session, op func(*mcpsdk.ClientSession) error) error {
	if h == nil {
		return errors.New("session: nil *Session")
	}
	h.mu.RLock()
	s := h.s
	if s == nil {
		h.mu.RUnlock()
		return ErrNoLiveSession
	}
	h.mu.RUnlock()
	return op(s)
}

// -----------------------------------------------------------------------------
// Write path
// -----------------------------------------------------------------------------

// RunWithSessionExclusive runs op while holding the write lock. Use [ExclusiveSession] for
// session replacement and close paths. Unlike the read helpers, op is still invoked when there
// is no live session (h.s is nil), because dialing, repair, and teardown need the exclusive lock
// on an empty holder.
func RunWithSessionExclusive(h *Session, op func(e *ExclusiveSession) error) error {
	if h == nil {
		return errors.New("session: nil *Session")
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	ex := ExclusiveSession{session: h}
	return op(&ex)
}

// -----------------------------------------------------------------------------
// Read helper
// -----------------------------------------------------------------------------

// SessionIDEquals reports whether a non-nil SDK session is present and its ID equals id.
func SessionIDEquals(h *Session, id string) bool {
	if h == nil || id == "" {
		return false
	}
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.s == nil {
		return false
	}
	return h.s.ID() == id
}
