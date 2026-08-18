package coffer

import (
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/x/purser"
)

// Test-only exports.

// ResetDefaultPurser clears the package singleton between tests.
func ResetDefaultPurser() {
	mu.Lock()
	defaultPurser = nil
	defaultJSONPurser = nil
	defaultStringPurser = nil
	defaultKeyring = nil
	mu.Unlock()
	credentials.SetPurser(nil)
	credentials.SetJSONPurser(nil)
	credentials.SetTransactionPurser(nil)
}

// SealShibbolethForTest seals the startup proof value (tests only).
func SealShibbolethForTest(lck purser.Locker) ([]byte, error) {
	return sealShibboleth(lck)
}
