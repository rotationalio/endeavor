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

	"github.com/stretchr/testify/require"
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

// TestULIDIdentifier_UnmarshalBinary_WrongLen verifies ErrInvalidULIDLen for
// non-16-byte inputs.
func TestULIDIdentifier_UnmarshalBinary_WrongLen(t *testing.T) {
	// Fifteen bytes is one short of a canonical ULID payload.
	_, err := coffer.ULIDIdentifier{}.UnmarshalBinary(make([]byte, 15))
	require.ErrorIs(t, err, coffer.ErrInvalidULIDLen)
}
