package coffer_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	cofferconst "go.rtnl.ai/endeavor/pkg/coffer/const"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/fields"
)

// TestOpenKeyring_ok binds default and named namespace lockers when config matches DB rows.
func TestOpenKeyring_ok(t *testing.T) {
	defLck := testLocker(t, conftest.TestCofferDefaultPEM)
	acmeLck := testLocker(t, conftest.TestCofferKey2PEM)
	rows := []*models.CofferKey{
		liveKeyRow(t, coffer.DefaultNamespace, defLck),
		liveKeyRow(t, "acme", acmeLck),
	}
	st := mockStoreWithKeys(t, rows...)
	cfg := config.CofferConfig{Keys: map[string]config.CofferKey{
		coffer.DefaultNamespace: config.CofferKey(conftest.TestCofferDefaultPEM),
		"acme":                  config.CofferKey(conftest.TestCofferKey2PEM),
	}}

	kr, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.NoError(t, err)
	_, err = kr.LockerFor(coffer.DefaultNamespace)
	require.NoError(t, err)
	_, err = kr.LockerFor("acme")
	require.NoError(t, err)
}

// TestOpenKeyring_autoRegistersMissingNamespace inserts a row when config adds a namespace.
func TestOpenKeyring_autoRegistersMissingNamespace(t *testing.T) {
	defLck := testLocker(t, conftest.TestCofferDefaultPEM)
	st := mockStoreWithKeys(t, liveKeyRow(t, coffer.DefaultNamespace, defLck))
	cfg := config.CofferConfig{Keys: map[string]config.CofferKey{
		coffer.DefaultNamespace: config.CofferKey(conftest.TestCofferDefaultPEM),
		"acme":                  config.CofferKey(conftest.TestCofferKey2PEM),
	}}

	kr, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.NoError(t, err)
	_, err = kr.LockerFor("acme")
	require.NoError(t, err)
}

// TestOpenKeyring_autoRegistersEmptyDatabase inserts the default namespace on first startup.
func TestOpenKeyring_autoRegistersEmptyDatabase(t *testing.T) {
	st := mockStoreWithKeys(t)
	_, err := coffer.OpenKeyring(context.Background(), st, defaultTestConfig())
	require.NoError(t, err)
}

// TestOpenKeyring_keyIDMismatch rejects when config key id differs from the live row.
func TestOpenKeyring_keyIDMismatch(t *testing.T) {
	defLck := testLocker(t, conftest.TestCofferDefaultPEM)
	st := mockStoreWithKeys(t, liveKeyRow(t, coffer.DefaultNamespace, defLck))
	cfg := config.CofferConfig{Keys: map[string]config.CofferKey{
		coffer.DefaultNamespace: config.CofferKey(conftest.TestCofferKey2PEM),
	}}
	_, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.Error(t, err)
	require.ErrorIs(t, err, coffer.ErrActiveSetMismatch)
	require.Contains(t, err.Error(), "retire")
}

// TestOpenKeyring_retiredRowAutoRegisters when the only row for a namespace is retired.
func TestOpenKeyring_retiredRowAutoRegisters(t *testing.T) {
	defLck := testLocker(t, conftest.TestCofferDefaultPEM)
	row := liveKeyRow(t, coffer.DefaultNamespace, defLck)
	row.Retired = fields.TimeNow()
	st := mockStoreWithKeys(t, row)
	_, err := coffer.OpenKeyring(context.Background(), st, defaultTestConfig())
	require.NoError(t, err)
}

// TestOpenKeyring_orphanLiveRow rejects when a live DB row is not in config.
func TestOpenKeyring_orphanLiveRow(t *testing.T) {
	defLck := testLocker(t, conftest.TestCofferDefaultPEM)
	row := liveKeyRow(t, coffer.DefaultNamespace, defLck)
	row.Namespace = "wrong"
	st := mockStoreWithKeys(t, row)
	_, err := coffer.OpenKeyring(context.Background(), st, defaultTestConfig())
	require.Error(t, err)
	require.ErrorIs(t, err, coffer.ErrActiveSetMismatch)
}

// TestOpenKeyring_badShibboleth rejects when shibboleth ciphertext does not open.
func TestOpenKeyring_badShibboleth(t *testing.T) {
	defLck := testLocker(t, conftest.TestCofferDefaultPEM)
	row := liveKeyRow(t, coffer.DefaultNamespace, defLck)
	row.Shibboleth = []byte{0, 1, 2, 3, 4, 5}
	st := mockStoreWithKeys(t, row)
	_, err := coffer.OpenKeyring(context.Background(), st, defaultTestConfig())
	require.Error(t, err)
	require.ErrorIs(t, err, coffer.ErrShibbolethFailed)
}

// TestOpenKeyring_activeSetMismatch rejects an extra live DB row not in config.
func TestOpenKeyring_activeSetMismatch(t *testing.T) {
	defLck := testLocker(t, conftest.TestCofferDefaultPEM)
	acmeLck := testLocker(t, conftest.TestCofferKey2PEM)
	st := mockStoreWithKeys(t, liveKeyRow(t, coffer.DefaultNamespace, defLck), liveKeyRow(t, "acme", acmeLck))
	_, err := coffer.OpenKeyring(context.Background(), st, defaultTestConfig())
	require.Error(t, err)
	require.ErrorIs(t, err, coffer.ErrActiveSetMismatch)
}

// TestOpenKeyring_editionMismatch rejects when row locker edition does not match the key.
func TestOpenKeyring_editionMismatch(t *testing.T) {
	defLck := testLocker(t, conftest.TestCofferDefaultPEM)
	row := liveKeyRow(t, coffer.DefaultNamespace, defLck)
	row.LockerEdition = "v0"
	st := mockStoreWithKeys(t, row)
	_, err := coffer.OpenKeyring(context.Background(), st, defaultTestConfig())
	require.Error(t, err)
	require.ErrorIs(t, err, coffer.ErrKeyEditionMismatch)
}

// TestShibbolethConstants_Untouched ENSURES THESE VALUES ARE NOT CHANGED!
func TestShibbolethConstants_Untouched(t *testing.T) {
	// ****** DO NOT CHANGE THESE VALUES! ******
	// ****** DO NOT CHANGE THESE VALUES! ******
	// ****** DO NOT CHANGE THESE VALUES! ******
	// ****** DO NOT CHANGE THESE VALUES! ******
	// ****** DO NOT CHANGE THESE VALUES! ******
	require.Equal(t, "_endeavor_coffer_shibboleth_namespace-72386cc", cofferconst.ShibbolethNS)
	require.Equal(t, "shibboleth_plaintext-72386cc", cofferconst.ShibbolethPlain)
}
