package coffer

import (
	"context"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/store"
	models "go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/x/purser"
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

// ExplainRetireFailureForTest exposes [explainRetireFailure] for unit tests.
func ExplainRetireFailureForTest(
	ctx context.Context,
	st store.CofferStore,
	row *models.CofferKey,
	active purser.Locker,
	retireErr error,
	gen int,
) error {
	return explainRetireFailure(ctx, st, row, active, retireErr, gen)
}
