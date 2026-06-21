package models_test

import (
	"bytes"

	. "go.rtnl.ai/endeavor/pkg/storev2/models"
	tsuite "go.rtnl.ai/tidal/suite"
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

//=============================================================================
// Helpers
//=============================================================================

func createConformanceCofferSecret() *CofferSecret {
	return &CofferSecret{
		Namespace:  "conformance",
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

	return a.Namespace == b.Namespace &&
		a.ID == b.ID &&
		bytes.Equal(a.Ciphertext, b.Ciphertext) &&
		bytes.Equal(a.KeyID, b.KeyID) &&
		equalTime(a.Created, b.Created) &&
		equalTime(a.Modified, b.Modified)
}
