package models_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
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
		Equal:  equalCofferSecret,
	})
}

func TestCofferSecret_Prepare(t *testing.T) {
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
		KeyID:      fxCofferKeyID.Bytes(),
	}
}

func updateConformanceCofferSecret(s *CofferSecret) {
	s.Ciphertext = []byte("encrypted-updated")
	s.KeyID = fxCofferKeyIDRotated.Bytes()
}

func equalCofferSecret(a, b *CofferSecret) bool {
	if a == nil || b == nil {
		return a == b
	}

	idA, errA := parseCofferKeyID(a.KeyID)
	idB, errB := parseCofferKeyID(b.KeyID)
	if errA != nil || errB != nil {
		return false
	}

	return a.Namespace == b.Namespace &&
		a.ID == b.ID &&
		bytes.Equal(a.Ciphertext, b.Ciphertext) &&
		idA == idB &&
		equalTime(a.Created, b.Created) &&
		equalTime(a.Modified, b.Modified)
}

func parseCofferKeyID(b []byte) (ulid.ULID, error) {
	switch len(b) {
	case 16:
		return ulid.Parse(b)
	case 36:
		return ulid.UUID(string(b))
	default:
		return ulid.ULID{}, ulid.ErrDataSize
	}
}
