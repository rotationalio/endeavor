package coffer

import (
	"context"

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

// ConfirmRetireKeyIDForTest exposes operator key-id confirmation for tests.
func ConfirmRetireKeyIDForTest(oldKeyID []byte, typed string) error {
	return confirmRetireKeyID(oldKeyID, typed)
}

// LockerFromPEMFileForTest exposes PEM file loading for tests.
func LockerFromPEMFileForTest(path string) (purser.Locker, error) {
	return lockerFromPEMFile(path)
}

// ShibbolethNSForTest is the shibboleth seal namespace (tests only).
func ShibbolethNSForTest() string { return shibbolethNS }

// ShibbolethPlainForTest is the shibboleth plaintext (tests only).
func ShibbolethPlainForTest() string { return shibbolethPlain }

// RejectLiveNamespaceForTest exposes namespace registration guard (tests only).
func RejectLiveNamespaceForTest(ctx context.Context, st CofferStore, ns string) error {
	return rejectLiveNamespace(ctx, st, ns)
}

// ConfirmKeyIDCharsForTest is the operator retire confirmation prefix length.
func ConfirmKeyIDCharsForTest() int { return confirmKeyIDChars }
