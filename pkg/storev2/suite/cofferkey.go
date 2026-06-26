package suite

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
)

// NewCofferKey returns a coffer key row for conformance tests.
func NewCofferKey() *models.CofferKey {
	return &models.CofferKey{
		KeyID:         []byte("conformance-key-id"),
		Namespace:     "conformance",
		LockerEdition: "v1",
		Shibboleth:    []byte("conformance-shibboleth"),
		Active:        true,
	}
}

// UpdateCofferKey mutates a coffer key row for update roundtrip tests.
func UpdateCofferKey(k *models.CofferKey) {
	k.Active = false
	k.Retired = sql.NullTime{Valid: true, Time: time.Now().UTC()}
}
