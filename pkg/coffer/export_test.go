package coffer

import (
	"fmt"

	"go.rtnl.ai/endeavor/pkg/store"
)

// ResetForTest clears the package default [purser.Purser] so [Default] and
// [MustDefault] tests are order-independent.
func ResetForTest() {
	mu.Lock()
	defaultPurser = nil
	mu.Unlock()
}

// MapErrForTest exposes [mapErr] for unit tests in package coffer_test.
func MapErrForTest(err error) error {
	return mapErr(err)
}

// InitHoldForTest mirrors the hold wiring step in [Init] for unit tests.
func InitHoldForTest(st store.CofferStore, resolver KeyIDResolver) error {
	_, err := NewSecretHold(st, resolver)
	if err != nil {
		return fmt.Errorf("%w: hold: %w", ErrInit, err)
	}
	return nil
}
