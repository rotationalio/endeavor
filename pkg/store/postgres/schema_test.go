package postgres_test

import (
	"hash/crc64"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/postgres"
)

func TestAdvisoryLock(t *testing.T) {
	// Because the advisory lock ID must be globally unique across all instances of
	// endeavor (to prevent migrations from running across multiple instances), it must
	// be set to a value that is not likely to be used by any other application.
	checksum := crc64.Checksum([]byte("endeavor-database-schema-advisory-lock-id"), crc64.MakeTable(crc64.ECMA))
	require.Equal(t, int64(checksum), postgres.AdvisoryLockID)
}
