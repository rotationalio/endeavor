package coffer

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/x/purser/hold"
	"go.rtnl.ai/x/purser/hold/holdtest"
)

// RunSecretHoldConformsIntegration runs [holdtest.HoldConforms] on [NewSecretHold]
// backed by st. Call this from the Postgres store integration suite. This cannot
// be in the coffer_test package because it needs to be called from the Postgres
// store integration suite.
func RunSecretHoldConformsIntegration(t *testing.T, st store.CofferStore) {
	t.Helper()
	holdtest.HoldConforms(t, func(tb *testing.T) hold.Hold {
		tb.Helper()
		h, err := NewSecretHold(st)
		if err != nil {
			tb.Fatalf("could not create secret hold: %v", err)
		}
		return h
	})
}
