// Package wait correlates OAuth 2.0 authorization "state" values with goroutines blocked until
// the user’s browser hits the registered redirect URI. [Registry] is transport-agnostic; Gin
// adapters live in [go.rtnl.ai/endeavor/pkg/oauth/client/callbacks]. Errors from [Registry.Complete]
// (unknown or expired state) are re-exported from [go.rtnl.ai/endeavor/pkg/oauth/client] for a single public surface.
package wait

import (
	"errors"
	"sync"
	"time"
)

// DefaultTTL is how long a pending authorization wait remains valid without completion.
const DefaultTTL = 15 * time.Minute

// Code carries the authorization response parameters delivered via redirect.
type Code struct {
	Code  string
	State string
}

// Result is sent once on the per-state channel when the HTTP callback runs, times out, or is cancelled.
type Result struct {
	Code Code
	Err  error
}

// Registry maps OAuth2 "state" query values to a waiter channel and caller-supplied metadata.
// T is caller-defined data correlated with that state (e.g. a stable resource key for post-callback work).
type Registry[T any] struct {
	mu      sync.Mutex
	ttl     time.Duration
	entries map[string]*entry[T]
}

// entry is a map entry for a state and its associated user data, channel, and deadline.
type entry[T any] struct {
	userData T
	ch       chan Result
	deadline time.Time
}

// NewRegistry returns an empty registry using ttl for pending waits (use [DefaultTTL] if zero).
func NewRegistry[T any](ttl time.Duration) *Registry[T] {
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	return &Registry[T]{
		ttl:     ttl,
		entries: make(map[string]*entry[T]),
	}
}

// Register allocates a buffered channel for state until [Registry.Complete], cancel, or TTL.
// The returned channel receives at most one [Result].
func (r *Registry[T]) Register(state string, userData T) chan Result {
	r.mu.Lock()
	defer r.mu.Unlock()
	ch := make(chan Result, 1)
	r.entries[state] = &entry[T]{
		userData: userData,
		ch:       ch,
		deadline: time.Now().Add(r.ttl),
	}
	return ch
}

// Complete unblocks the waiter registered for state.
//
//   - If state is unknown or expired, returns (zero, false, [ErrUnknownOrExpiredState]).
//   - If the IdP returned an error, missing code, or state mismatch, the waiter is notified with
//     an error and returns (zero, false, nil).
//   - On success, returns (userData, true, nil) from registration.
func (r *Registry[T]) Complete(state, code, stateQuery, oauthErr string) (userData T, success bool, err error) {
	// Retrieve the entry for the state and delete it from the registry.
	var zero T
	r.mu.Lock()
	e, ok := r.entries[state]
	if ok {
		delete(r.entries, state)
	}
	r.mu.Unlock()

	// Unknown or expired state
	if !ok {
		return zero, false, ErrUnknownOrExpiredState
	}

	// Function to notify the waiter with an error.
	errNotify := func(err error) {
		select {
		case e.ch <- Result{Err: err}:
		default:
		}
	}

	// IdP error
	if oauthErr != "" {
		errNotify(errors.Join(ErrAuthorizationFromIdP, &IdPQueryError{QueryValue: oauthErr}))
		return zero, false, nil
	}

	// Missing code
	if code == "" {
		errNotify(ErrMissingCode)
		return zero, false, nil
	}

	// State mismatch
	if stateQuery != "" && stateQuery != state {
		errNotify(ErrStateMismatch)
		return zero, false, nil
	}

	e.ch <- Result{Code: Code{Code: code, State: state}}
	return e.userData, true, nil
}

// Cancel removes a pending wait without notifying (e.g. connect context cancelled).
func (r *Registry[T]) Cancel(state string) {
	r.mu.Lock()
	delete(r.entries, state)
	r.mu.Unlock()
}

// DropExpired drops stale entries and fails any blocked fetcher with timeout.
func (r *Registry[T]) DropExpired() {
	now := time.Now()
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, e := range r.entries {
		if now.After(e.deadline) {
			delete(r.entries, k)
			select {
			case e.ch <- Result{Err: ErrAuthorizationTimedOut}:
			default:
			}
		}
	}
}
