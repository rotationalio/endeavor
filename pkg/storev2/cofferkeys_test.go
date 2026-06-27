package store_test

import (
	"time"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/endeavor/pkg/storev2/suite/testdata"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/x/dsn"
)

//=============================================================================
// CofferKey
//=============================================================================

// TestCofferKeyCRUDRoundTrip verifies create, list, retrieve, and retire through Store.
func (s *storeSuite) TestCofferKeyCRUDRoundTrip() {
	ctx := s.Context()

	key := suite.NewCofferKey()
	key.KeyID = []byte("store-roundtrip-key")
	key.Namespace = "store-roundtrip-ns"
	require.NoError(s.T(), s.Store.CreateCofferKey(ctx, key))

	rows, err := s.Store.ListCofferKeys(ctx, (&filter.Filter{}).
		Where("namespace", filter.Eq, key.Namespace))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.Equal(s.T(), key.Namespace, rows[0].Namespace)

	retrieved, err := s.Store.RetrieveCofferKey(ctx, key.KeyID)
	require.NoError(s.T(), err)
	require.True(s.T(), retrieved.Active)
	require.Equal(s.T(), key.LockerEdition, retrieved.LockerEdition)

	retired := time.Now().UTC().Truncate(time.Millisecond)
	require.NoError(s.T(), s.Store.MarkCofferKeyRetired(ctx, key.KeyID, retired))

	updated, err := s.Store.RetrieveCofferKey(ctx, key.KeyID)
	require.NoError(s.T(), err)
	require.False(s.T(), updated.Active)
	require.False(s.T(), updated.Retired.IsZero())
}

// TestCofferKeyMarkRetiredBlockedBySecret verifies retire fails while a secret references the key.
func (s *storeSuite) TestCofferKeyMarkRetiredBlockedBySecret() {
	ctx := s.Context()

	s.applyTestFixture("coffer_key_retire_blocked.sql")

	err := s.Store.MarkCofferKeyRetired(ctx, testdata.CofferKeyRetireBlockedKeyID.Bytes(), time.Now().UTC())
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestCofferKeyLockCofferTablesSQLite verifies SQLite returns ErrUnimplemented for CLI locking.
func (s *storeSuite) TestCofferKeyLockCofferTablesSQLite() {
	if s.DSN().Provider != dsn.SQLite3 {
		s.T().Skip("sqlite-only")
	}
	err := s.Store.LockCofferTables(s.Context())
	require.ErrorIs(s.T(), err, errors.ErrUnimplemented)
}
