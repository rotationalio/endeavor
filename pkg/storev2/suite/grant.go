package suite

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/ulid"
)

// NewGrant returns a grant row for conformance tests.
func NewGrant() *models.Grant {
	return &models.Grant{
		ResourceType: enum.GrantKindMediaServe,
		ResourceID:   ulid.MakeSecure(),
		SignedToken:  []byte("signed"),
		ExpiresAt:    time.Now().UTC().Add(time.Hour),
		MaxUses:      1,
		UseCount:     0,
	}
}

// UpdateGrant mutates a grant row for update roundtrip tests.
func UpdateGrant(g *models.Grant) {
	g.UseCount = 1
	g.Modified = time.Now().UTC()
}
