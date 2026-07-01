package coffer

import (
	"go.rtnl.ai/x/purser"
)

// Test-only exports.

// ResetDefaultPurser clears the package singleton between tests.
func ResetDefaultPurser() {
	mu.Lock()
	defaultPurser = nil
	mu.Unlock()
}

// SealShibbolethForTest seals the startup proof value (tests only).
func SealShibbolethForTest(lck purser.Locker) ([]byte, error) {
	return sealShibboleth(lck)
}

// ShibbolethNSForTest is the shibboleth seal namespace (tests only).
func ShibbolethNSForTest() string { return shibbolethNS }

// ShibbolethPlainForTest is the shibboleth plaintext (tests only).
func ShibbolethPlainForTest() string { return shibbolethPlain }
