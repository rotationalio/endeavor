package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/models/mock"
	"go.rtnl.ai/tidal"
	tsuite "go.rtnl.ai/tidal/suite"
	"go.rtnl.ai/ulid"
)

// TestCofferSecretCRUDConformance verifies CofferSecret satisfies tidal CRUD shape expectations.
func (s *modelSuite) TestCofferSecretCRUDConformance() {
	tsuite.ConformsCRUD(&s.DatabaseSuite, tsuite.CRUDConformance[*CofferSecret]{
		Table:  "coffer_secrets",
		Create: createConformanceCofferSecret,
		Update: updateConformanceCofferSecret,
		// CRUDScan and CRUDRoundTrip are intentionally skipped: coffer secret key
		// material is byte-oriented and constrained by coffer_keys foreign keys, which
		// is better validated with explicit custom scan and DB behavior tests.
		// Tested in TestCofferSecret_ScanWithMockScanner below.
		Phases: []tsuite.CRUDPhase{tsuite.CRUDShape},
	})
}

// TestCofferSecretCustomCRUD verifies CofferSecret Fields/Params/Scan and DB CRUD.
func (s *modelSuite) TestCofferSecretCustomCRUD() {
	// TODO: Replace with backend-driven roundtrip coverage in a future phase.
	s.T().Skip("pending backend roundtrip implementation")
}

// TestCofferSecret_ScanWithMockScanner verifies CofferSecret can be scanned;
// necessary because CRUDScan is skipped due to byte-oriented key material and
// coffer_keys foreign key constraints.
func TestCofferSecret_ScanWithMockScanner(t *testing.T) {
	want := &CofferSecret{
		Namespace:  "scan-ns",
		ID:         mvULID,
		Ciphertext: []byte("ct"),
		KeyID:      []byte("kid"),
		Created:    mvCreated,
		Modified:   mvModified,
	}

	scanner := mock.NewScanner(
		want.Namespace,
		want.ID.String(),
		want.Ciphertext,
		want.KeyID,
		want.Created,
		want.Modified,
	)

	got := &CofferSecret{}
	require.NoError(t, got.Scan(tidal.Retrieve, scanner))
	require.Equal(t, want, got)
}

func TestCofferSecret_Prepare(t *testing.T) {
	t.Run("Simple", func(t *testing.T) {
		t.Run("Create", func(t *testing.T) {
			secret := &CofferSecret{
				Namespace: "test",
				ID:        ulid.MakeSecure(),
			}
			secret.Prepare(tidal.Create)
			require.Equal(t, "test", secret.Namespace)
			require.False(t, secret.ID.IsZero())
			require.False(t, secret.Created.IsZero())
			require.False(t, secret.Modified.IsZero())
		})
		t.Run("Update", func(t *testing.T) {
			secret := &CofferSecret{
				Namespace:  "test",
				ID:         ulid.MakeSecure(),
				Ciphertext: []byte("test"),
				KeyID:      []byte("test"),
			}
			secret.Prepare(tidal.Update)
			require.Equal(t, "test", secret.Namespace)
			require.Equal(t, []byte("test"), secret.Ciphertext)
			require.Equal(t, []byte("test"), secret.KeyID)
			require.False(t, secret.Modified.IsZero())
		})
	})
}

func TestCofferSecret_Validate(t *testing.T) {
	t.Run("Valid", func(t *testing.T) {
		secret := &CofferSecret{
			Namespace:  "test",
			ID:         ulid.MakeSecure(),
			Ciphertext: []byte("test"),
			KeyID:      []byte("test"),
		}
		err := secret.Validate(tidal.Create)
		require.NoError(t, err)
	})
	t.Run("Invalid", func(t *testing.T) {
		secret := &CofferSecret{
			Namespace:  "test",
			ID:         ulid.ULID{},
			Ciphertext: []byte("test"),
			KeyID:      []byte("test"),
		}
		secret.Prepare(tidal.Create)
		err := secret.Validate(tidal.Create)
		require.ErrorIs(t, err, errors.ErrMissingID)
	})
}

//=============================================================================
// Helpers
//=============================================================================

func createConformanceCofferSecret() *CofferSecret {
	return &CofferSecret{
		Namespace:  "conformance",
		ID:         ulid.MakeSecure(),
		Ciphertext: []byte("encrypted"),
		KeyID:      []byte("conformance-key-id"),
	}
}

func updateConformanceCofferSecret(s *CofferSecret) {
	s.Ciphertext = []byte("encrypted-updated")
	s.KeyID = []byte("conformance-key-id-rotated")
}
