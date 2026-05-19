package coffer_test

import (
	"context"
	"database/sql"
	"encoding/hex"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	cofferv1 "go.rtnl.ai/endeavor/pkg/coffer/v1"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/purser"
	"go.rtnl.ai/x/purser/keyring/memring"
)

// TestRetire_DryRunRollsBack pins the dry-run contract: [coffer.Retire] must
// open and re-seal every row sealed under the retiring generation, increment
// ReEncrypted, but never invoke CAS or RetireCofferKey on the store. The
// ListSecrets call-count assertion guards against accidentally splitting the
// single dry-run pass into batched iterations (which would loop forever
// because dry-run cannot shrink the filter).
func TestRetire_DryRunRollsBack(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, kids, lockers := setupKeyring(t, 1, 2)
	retireID := kids[1]

	ns := "test"
	id := ulid.Make()
	ct, err := lockers[1].Seal(ns, []byte("secret"))
	require.NoError(t, err)

	st.OnCountSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (int64, error) {
		return 1, nil
	}
	st.OnListSecrets = func(_ context.Context, _ *models.CofferSecretCursor) (*models.CofferSecretPage, error) {
		return &models.CofferSecretPage{
			Secrets: []*models.CofferSecret{{
				Namespace: ns, ID: id, Ciphertext: ct, KeyID: retireID,
			}},
		}, nil
	}
	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{Generation: 1, KeyID: retireID, Retired: sql.NullTime{}}, nil
	}

	report, err := coffer.Retire(context.Background(), st, kr, 1, 100, true)
	require.NoError(t, err)
	require.Equal(t, 1, report.ReEncrypted)
	require.False(t, report.Retired)
	st.AssertCalls(t, "CompareAndSwapSecret", 0)
	st.AssertCalls(t, "RetireCofferKey", 0)
	st.AssertCalls(t, "ListSecrets", 1)
}

// TestRetire_RefusesActive pins the active-key invariant: retiring the
// active write generation must fail with [coffer.ErrRetireActiveGen] so a
// misconfigured CLI invocation cannot strand the active locker.
func TestRetire_RefusesActive(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)
	kr, kids, _ := setupKeyring(t, 1, 2)
	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return &models.CofferKey{Generation: 2, KeyID: kids[2], Retired: sql.NullTime{}}, nil
	}
	_, retireErr := coffer.Retire(context.Background(), st, kr, 2, 100, false)
	require.ErrorIs(t, retireErr, coffer.ErrRetireActiveGen)
}

//=============================================================================
// Helpers
//=============================================================================

// setupKeyring builds an in-memory [coffer.Keyring] populated with one
// distinct v1 locker per generation in gens. The LAST generation in gens is
// treated as the active write key; earlier generations are registered as
// "others" with passwords XOR-tweaked off the test password so each derives
// a distinct key id. Returns the keyring plus parallel maps of generation
// to key id and generation to locker for assertions.
func setupKeyring(t *testing.T, gens ...int) (*coffer.Keyring, map[int][]byte, map[int]purser.Locker) {
	t.Helper()
	pwHex := conftest.TestCofferKeyHex
	pw, err := hex.DecodeString(pwHex)
	require.NoError(t, err)
	defer purser.Zero(pw)

	activeMaterial, err := cofferv1.Fresh(pw)
	require.NoError(t, err)
	defer purser.Zero(activeMaterial.Salt)
	lck := activeMaterial.Locker

	var others []purser.Locker
	kids := make(map[int][]byte)
	lockers := make(map[int]purser.Locker)
	for i, g := range gens {
		if i == len(gens)-1 {
			kids[g] = lck.KeyID()
			lockers[g] = lck
			continue
		}
		pw2 := append([]byte(nil), pw...)
		pw2[0] ^= byte(g)
		material, err := cofferv1.Fresh(pw2)
		require.NoError(t, err)
		purser.Zero(pw2)
		purser.Zero(material.Salt)
		l2 := material.Locker
		others = append(others, l2)
		kids[g] = l2.KeyID()
		lockers[g] = l2
	}
	activeGen := gens[len(gens)-1]
	kids[activeGen] = lck.KeyID()
	lockers[activeGen] = lck

	m, err := memring.New(lck, others...)
	require.NoError(t, err)
	return coffer.NewFromMemring(m), kids, lockers
}
