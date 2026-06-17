package models_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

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
