package daikon

import (
	"sync"
	"time"
)

var (
	epochMu sync.Mutex
	epoch   uint64
)

func resetEpoch() {
	epochMu.Lock()
	epoch = 0
	epochMu.Unlock()
}

// ResetEpoch clears the server-run epoch. It is intended for tests.
func ResetEpoch() {
	resetEpoch()
}

// beginEpoch starts the server-run epoch. Called from [Start].
func beginEpoch() uint64 {
	epochMu.Lock()
	defer epochMu.Unlock()
	epoch = uint64(time.Now().UnixNano())
	return epoch
}

// BeginEpoch returns the active server-run epoch, starting one when none is active.
func BeginEpoch() uint64 {
	epochMu.Lock()
	defer epochMu.Unlock()
	if epoch == 0 {
		epoch = uint64(time.Now().UnixNano())
	}
	return epoch
}

// BumpEpoch advances the server-run epoch so queued tasks stamped with the
// prior value are rejected on delivery.
func BumpEpoch() uint64 {
	epochMu.Lock()
	defer epochMu.Unlock()
	epoch++
	return epoch
}

// Epoch returns the active server-run epoch.
func Epoch() uint64 {
	epochMu.Lock()
	defer epochMu.Unlock()
	return epoch
}

// IsStaleEpoch reports whether gen is from a prior server-run epoch.
func IsStaleEpoch(gen uint64) bool {
	epochMu.Lock()
	defer epochMu.Unlock()
	return gen != epoch
}
