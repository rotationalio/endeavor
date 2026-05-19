package coffer_test

import (
	"context"
	"database/sql"
	"encoding/hex"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	cofferv1 "go.rtnl.ai/endeavor/pkg/coffer/v1"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/x/purser"
	"go.rtnl.ai/x/purser/keyring/keyringtest"
	"go.rtnl.ai/x/purser/keyring/memring"
	"go.rtnl.ai/x/rlog"
	rtesting "go.rtnl.ai/x/rlog/testing"
)

// TestKeyring_Conforms runs the upstream [keyringtest.KeyringConforms]
// suite against [coffer.Keyring] wrapped over a memring; ensures coffer's
// keyring honours every documented [purser.Keyring] invariant (Active,
// Lookup, Register, SetActive, RouteKeyID semantics).
func TestKeyring_Conforms(t *testing.T) {
	keyringtest.KeyringConforms(t, func(active purser.Locker, others ...purser.Locker) (purser.Keyring, error) {
		m, err := memring.New(active, others...)
		if err != nil {
			return nil, err
		}
		return coffer.NewFromMemring(m), nil
	})
}

// TestOpenKeyring_EmptyTable_BootstrapsGen1 pins the first-run contract:
// when coffer_keys is empty and cfg names generation 1, [coffer.OpenKeyring]
// must auto-bootstrap a row for that generation rather than refuse to start.
func TestOpenKeyring_EmptyTable_BootstrapsGen1(t *testing.T) {
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{1: config.CofferPassword(testPasswordHex(t))}}

	st := openMock(t)
	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) { return nil, nil }
	var created *models.CofferKey
	st.OnCreateCofferKey = func(_ context.Context, row *models.CofferKey) error {
		created = row
		return nil
	}

	kr, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.NoError(t, err)
	require.NotNil(t, kr)
	require.NotNil(t, created)
	require.Equal(t, 1, created.Generation)
}

// TestOpenKeyring_VerifyOnly_NoBootstrap pins the steady-state contract:
// when every cfg.Keys generation already exists in coffer_keys, OpenKeyring
// must verify against the stored salt/derive_params and must NOT call
// CreateCofferKey.
func TestOpenKeyring_VerifyOnly_NoBootstrap(t *testing.T) {
	st := openMock(t)
	row := rowFromPassword(t, 1, testPassword(t))
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{1: config.CofferPassword(testPasswordHex(t))}}

	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) { return []*models.CofferKey{row}, nil }
	st.OnCreateCofferKey = func(context.Context, *models.CofferKey) error { return nil }

	kr, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.NoError(t, err)
	require.NotNil(t, kr)
	st.AssertCalls(t, "CreateCofferKey", 0)
}

// TestOpenKeyring_WrongPassword_Errors verifies the key-id verification
// invariant: if cfg supplies the wrong password for a stored generation, the
// derived key id will not match coffer_keys.key_id and OpenKeyring must
// return [coffer.ErrKeyIDMismatch] (not a generic verification failure).
func TestOpenKeyring_WrongPassword_Errors(t *testing.T) {
	st := openMock(t)
	pw := testPassword(t)
	row := rowFromPassword(t, 1, pw)
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"),
	}}

	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) { return []*models.CofferKey{row}, nil }

	_, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.ErrorIs(t, err, coffer.ErrKeyIDMismatch)
}

// TestOpenKeyring_RetiredRow_SkippedFromValidation pins the retirement
// contract: a retired coffer_keys row is ignored by validation (its locker
// is not loaded into the keyring) so operators can drop the retired
// generation's password from cfg.Keys without breaking startup.
func TestOpenKeyring_RetiredRow_SkippedFromValidation(t *testing.T) {
	st := openMock(t)
	row1 := rowFromPassword(t, 1, testPassword(t))
	row1.Retired = sql.NullTime{Valid: true, Time: row1.Created}
	pw2, _ := hex.DecodeString("fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210")
	row2 := rowFromPassword(t, 2, pw2)

	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{2: "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"}}
	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return []*models.CofferKey{row1, row2}, nil
	}

	kr, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.NoError(t, err)
	_, ok := kr.Lookup(row1.KeyID)
	require.False(t, ok)
}

// TestOpenKeyring_Bootstrap_EmitsWarnLog asserts that auto-bootstrap emits
// the documented "coffer key bootstrapped" WARN log entry so operators have
// a visible audit trail for any new key generation written by startup.
func TestOpenKeyring_Bootstrap_EmitsWarnLog(t *testing.T) {
	ch := rtesting.NewCapturingTestHandler(t)
	prev := rlog.Default()
	rlog.SetDefault(rlog.New(slog.New(ch)))
	t.Cleanup(func() { rlog.SetDefault(prev) })

	st := openMock(t)
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{1: config.CofferPassword(testPasswordHex(t))}}

	_, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.NoError(t, err)

	var found bool
	for _, rec := range ch.Records() {
		if rec.Level == slog.LevelWarn && rec.Message == "coffer key bootstrapped" {
			found = true
			break
		}
	}
	require.True(t, found, "expected WARN log: coffer key bootstrapped")
}

//=============================================================================
// Helpers
//=============================================================================

// testPasswordHex returns the shared 32-byte hex-encoded coffer password
// used across keyring tests (a stable known-good value from conftest).
func testPasswordHex(t *testing.T) string {
	t.Helper()
	return conftest.TestCofferKeyHex
}

// testPassword decodes [testPasswordHex] into raw password bytes for direct
// passing to [cofferv1.Fresh] / [cofferv1.Derive].
func testPassword(t *testing.T) []byte {
	t.Helper()
	b, err := hex.DecodeString(testPasswordHex(t))
	require.NoError(t, err)
	return b
}

// rowFromPassword mints a fresh v1 [models.CofferKey] for generation gen by
// deriving the locker from pw and capturing the resulting salt, key id, and
// derive_params; intended as a setup helper for OpenKeyring tests.
func rowFromPassword(t *testing.T, gen int, pw []byte) *models.CofferKey {
	t.Helper()
	material, err := cofferv1.Fresh(pw)
	require.NoError(t, err)
	return &models.CofferKey{
		Generation:   gen,
		Locker:       cofferv1.Name,
		KeyID:        material.Locker.KeyID(),
		Salt:         material.Salt,
		DeriveParams: material.DeriveParams,
		Retired:      sql.NullTime{},
	}
}

// openMock opens a fresh in-memory mock [mock.Store] and fails the test if
// construction errors; saves the require.NoError boilerplate in every test.
func openMock(t *testing.T) *mock.Store {
	t.Helper()
	st, err := mock.Open(nil)
	require.NoError(t, err)
	return st
}
