package coffer

// Integration helpers: hold conformance against a [store.CofferStore].

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/x/purser/hold"
	"go.rtnl.ai/x/purser/hold/holdtest"
)

// nullLockerMagic is the magic prefix for NULL locker ciphertexts.
var nullLockerMagic = []byte("NULL")

// keyIDforHoldConformanceTesting implements [KeyResolver] for Hold conformance
// testing; it returns a fixed key ID for NULL locker ciphertexts.
func keyIDforHoldConformanceTesting(ciphertext []byte) ([]byte, error) {
	if len(ciphertext) < len(nullLockerMagic) || !bytes.Equal(ciphertext[:len(nullLockerMagic)], nullLockerMagic) {
		return nil, fmt.Errorf("ciphertext is not from NULL locker; keyIDforHoldConformanceTesting is only for conformance testing!")
	}
	return []byte("test-key-id"), nil
}

// keyIDforHoldConformanceTesting implements [KeyResolver]
var _ KeyResolver = keyIDforHoldConformanceTesting

// RunSecretHoldConformsIntegration runs [holdtest.HoldConforms] on [NewSecretHold] backed by st.
func RunSecretHoldConformsIntegration(t *testing.T, st store.CofferStore) {
	t.Helper()
	h, err := NewSecretHold(st, keyIDforHoldConformanceTesting)
	require.NoError(t, err)
	holdtest.HoldConforms(t, func(tb *testing.T) hold.Hold {
		tb.Helper()
		return h
	})
}
