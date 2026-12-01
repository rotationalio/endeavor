package cli

// Test-only exports.

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/x/purser"
)

// ConfirmRetireKeyIDForTest exposes operator key-id confirmation for tests.
func ConfirmRetireKeyIDForTest(oldKeyID []byte, typed string) error {
	return confirmRetireKeyID(oldKeyID, typed)
}

// LockerFromPEMFileForTest exposes PEM file loading for tests.
func LockerFromPEMFileForTest(path string) (purser.Locker, error) {
	return lockerFromPEMFile(path)
}

// RejectLiveNamespaceForTest exposes namespace registration guard (tests only).
func RejectLiveNamespaceForTest(ctx context.Context, st coffer.CofferStore, ns string) error {
	return rejectLiveNamespace(ctx, st, ns)
}

// ConfirmKeyIDCharsForTest is the operator retire confirmation prefix length.
func ConfirmKeyIDCharsForTest() int { return confirmKeyIDChars }
