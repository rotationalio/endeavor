package coffer

// Production-package helper for integration tests: not in a *_test.go file so
// downstream packages (e.g. pkg/store/postgres) can call into it from their
// own integration suites without copy-pasting the keyring setup boilerplate.

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/x/purser/hold"
	"go.rtnl.ai/x/purser/hold/holdtest"
)

// RunSecretHoldConformsIntegration runs [holdtest.HoldConforms] on [NewSecretHold]
// backed by st. Call this from the Postgres store integration suite.
func RunSecretHoldConformsIntegration(t *testing.T, st store.CofferStore) {
	t.Helper()
	h, err := NewSecretHold(st, StaticKeyIDResolver([]byte("coffer-conformance-key")))
	require.NoError(t, err, "could not create secret hold")
	holdtest.HoldConforms(t, func(tb *testing.T) hold.Hold {
		tb.Helper()
		return h
	})
}
