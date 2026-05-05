package mock

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

type Mock struct {
	callMu sync.RWMutex
	calls  map[string]int
}

func (m *Mock) call(op string) {
	m.callMu.Lock()
	defer m.callMu.Unlock()
	if m.calls == nil {
		m.calls = make(map[string]int)
	}
	m.calls[op]++
}

func (m *Mock) AssertCalled(t testing.TB, op string, expected int) {
	t.Helper()
	m.callMu.RLock()
	defer m.callMu.RUnlock()
	require.NotNil(t, m.calls, "mock has not been called at all")
	require.Equal(t, expected, m.calls[op], "expected mock operation %s to be called %d times, got %d", op, expected, m.calls[op])
}

func (m *Mock) AssertNotCalled(t testing.TB, op string) {
	t.Helper()
	m.callMu.RLock()
	defer m.callMu.RUnlock()

	require.True(t, m.calls == nil || m.calls[op] == 0, "expected mock operation %s to not be called")
}
