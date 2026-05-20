// Package coffer_test holds conformance tests for [go.rtnl.ai/endeavor/pkg/coffer].
//
//   - identifier_test.go: IdentifierConforms on ULIDIdentifier (no database).
//
// Live Postgres hold conformance on [go.rtnl.ai/endeavor/pkg/coffer.SecretHold]
// runs from [go.rtnl.ai/endeavor/pkg/store/postgres_test.storeTestSuite] via
// [coffer.RunSecretHoldConformsIntegration] after endeavor_test db is created
// (see store_test.go).
package coffer_test

import (
	"testing"

	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/x/purser/hold/identifier/identifiertest"
)

// TestULIDIdentifierConforms runs [identifiertest.IdentifierConforms] on
// [coffer.ULIDIdentifier].
//
// It is not skipped under -short because it does not need Postgres.
func TestULIDIdentifierConforms(t *testing.T) {
	identifiertest.IdentifierConforms(t, coffer.ULIDIdentifier{})
}

//=============================================================================
// Future Testing TODOs
//=============================================================================

// TestULIDIdentifier_UnmarshalBinary_WrongLen verifies ErrInvalidULIDLen for
// non-16-byte inputs.
func TestULIDIdentifier_UnmarshalBinary_WrongLen(t *testing.T) {
	// TODO: implement
	t.Skip("sev 2: ULIDIdentifier.UnmarshalBinary(short src) → coffer.ErrInvalidULIDLen")
}
