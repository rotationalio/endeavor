package store_test

import (
	"github.com/stretchr/testify/require"
	eerrors "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/storev2/suite"
	"go.rtnl.ai/endeavor/pkg/storev2/suite/testdata"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// CofferSecret
//=============================================================================

// TestCofferSecretCRUDRoundTrip verifies create, list, retrieve, update, and delete through Store.
func (s *storeSuite) TestCofferSecretCRUDRoundTrip() {
	ctx := s.Context()

	secret := suite.NewCofferSecret(ulid.ULID{})
	secret.Namespace = "store-secret-ns"
	require.NoError(s.T(), s.Store.CreateCofferSecret(ctx, secret))

	rows, err := s.Store.ListCofferSecrets(ctx, (&filter.Filter{}).
		Where("namespace", filter.Eq, secret.Namespace).
		Where("id", filter.Eq, secret.ID))
	require.NoError(s.T(), err)
	require.Len(s.T(), rows, 1)
	require.True(s.T(), suite.EqualCofferSecret(secret, rows[0]))

	retrieved, err := s.Store.RetrieveCofferSecret(ctx, secret.Namespace, secret.ID)
	require.NoError(s.T(), err)
	require.True(s.T(), suite.EqualCofferSecret(secret, retrieved))

	suite.UpdateCofferSecret(retrieved)
	require.NoError(s.T(), s.Store.UpdateCofferSecret(ctx, retrieved))

	updated, err := s.Store.RetrieveCofferSecret(ctx, secret.Namespace, secret.ID)
	require.NoError(s.T(), err)
	require.Equal(s.T(), []byte("encrypted-updated"), updated.Ciphertext)

	require.NoError(s.T(), s.Store.DeleteCofferSecret(ctx, secret.Namespace, secret.ID))

	_, err = s.Store.RetrieveCofferSecret(ctx, secret.Namespace, secret.ID)
	require.ErrorIs(s.T(), err, tidal.ErrNotFound)
}

// TestCofferSecretCountByKeyID verifies count filters by key_id.
func (s *storeSuite) TestCofferSecretCountByKeyID() {
	ctx := s.Context()

	keyID := suite.CofferKeyID.Bytes()
	n, err := s.Store.CountCofferSecrets(ctx, (&filter.Filter{}).Where("key_id", filter.Eq, []byte("missing-key-id")))
	require.NoError(s.T(), err)
	require.Zero(s.T(), n)

	s.applyTestFixture("coffer_secret_count.sql")

	n, err = s.Store.CountCofferSecrets(ctx, (&filter.Filter{}).Where("key_id", filter.Eq, keyID))
	require.NoError(s.T(), err)
	require.Equal(s.T(), int64(1), n)
}

// TestCofferSecretCompareAndSwap verifies CAS update and failure paths.
func (s *storeSuite) TestCofferSecretCompareAndSwap() {
	ctx := s.Context()
	t := s.T()

	s.applyTestFixture("coffer_secret_cas.sql")

	const namespace = "fixture-cas"
	newCipher := []byte("cipher-v2")
	newKeyID := suite.CofferKeyIDRotated.Bytes()
	require.NoError(t, s.Store.CompareAndSwapCofferSecret(ctx, namespace, testdata.CofferSecretCASID,
		[]byte("cipher-v1"), newCipher, newKeyID))

	updated, err := s.Store.RetrieveCofferSecret(ctx, namespace, testdata.CofferSecretCASID)
	require.NoError(t, err)
	require.Equal(t, newCipher, updated.Ciphertext)

	err = s.Store.CompareAndSwapCofferSecret(ctx, namespace, testdata.CofferSecretCASID,
		[]byte("cipher-v1"), []byte("cipher-v3"), newKeyID)
	require.ErrorIs(t, err, eerrors.ErrCASFailed)
}
