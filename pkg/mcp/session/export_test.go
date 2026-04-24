package session

import mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"

// SetClientSessionForTest sets the holder’s live SDK session pointer (or clears it when s is nil).
// Only for this package’s external tests; *_test.go is excluded from non-test builds.
func SetClientSessionForTest(h *Session, s *mcpsdk.ClientSession) {
	if h == nil {
		return
	}
	h.mu.Lock()
	h.s = s
	h.mu.Unlock()
}
