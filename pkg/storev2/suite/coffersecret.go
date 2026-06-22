package suite

import (
	"bytes"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
)

// NewCofferSecret returns a coffer secret row for conformance tests.
func NewCofferSecret() *models.CofferSecret {
	return &models.CofferSecret{
		Namespace:  "conformance",
		Ciphertext: []byte("encrypted"),
		KeyID:      CofferKeyID.Bytes(),
	}
}

// UpdateCofferSecret mutates a coffer secret row for update roundtrip tests.
func UpdateCofferSecret(s *models.CofferSecret) {
	s.Ciphertext = []byte("encrypted-updated")
	s.KeyID = CofferKeyIDRotated.Bytes()
}

// EqualCofferSecret compares two coffer secret rows for equality.
func EqualCofferSecret(a, b *models.CofferSecret) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.Namespace == b.Namespace &&
		a.ID == b.ID &&
		bytes.Equal(a.Ciphertext, b.Ciphertext) &&
		bytes.Equal(a.KeyID, b.KeyID) &&
		EqualTime(a.Created, b.Created) &&
		EqualTime(a.Modified, b.Modified)
}
