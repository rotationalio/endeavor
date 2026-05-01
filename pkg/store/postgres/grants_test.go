package postgres_test

import (
	"context"
	"sync"
	"time"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/vero"
)

// TestRedeemGrant_singleUseConcurrency verifies that concurrent redeem calls for a
// single-use grant cannot exceed max_uses because the row stays locked until commit.
func (s *storeTestSuite) TestRedeemGrant_singleUseConcurrency() {
	ctx := context.Background()
	mediaID := MustParseHexULID("0199ce8d000100000000000000000001")

	// Build a real Vero token + signed payload matching production Issue().
	grantID := ulid.MakeSecure()
	expires := time.Now().UTC().Add(30 * time.Minute)

	idBytes, err := grantID.MarshalBinary()
	s.NoError(err)

	tok, err := vero.New(idBytes, expires)
	s.NoError(err)

	vt, st, err := tok.Sign()
	s.NoError(err)
	raw := vt.String()

	signedBytes, err := st.MarshalBinary()
	s.NoError(err)

	// Insert a single-use grant row (max_uses=1, kind=mediaserve).
	row := &models.Grant{
		BaseModel:   models.BaseModel{ID: grantID},
		GrantKind:   enum.GrantKindMediaServe,
		ResourceID:  mediaID,
		SignedToken: signedBytes,
		ExpiresAt:   expires,
		MaxUses:     1,
		UseCount:    0,
	}

	err = s.store.CreateGrant(ctx, row)
	s.NoError(err)

	// Hammer Redeem concurrently; row lock + delete-on-last-use must
	// allow exactly one success and seven failures for this grant.
	var wg sync.WaitGroup
	var okCount, failCount int
	var mu sync.Mutex

	// Eight concurrent redeemers: exactly one should win the row lock + delete for max_uses=1.
	for range 8 {
		wg.Go(func() {
			_, err := s.store.RedeemGrant(ctx, raw)
			mu.Lock()
			defer mu.Unlock()
			if err == nil {
				okCount++
			} else {
				failCount++
			}
		})
	}

	wg.Wait()
	s.Equal(1, okCount, "exactly one redeem should succeed for max_uses=1")
	s.Equal(7, failCount, "other redeem attempts should fail once the grant is consumed")
}
