package coffer_test

// Shared test fixtures for coffer unit tests.

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	endeavorerrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	models "go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/x/purser"
)

// testLocker returns a locker built from a conftest base64 key constant.
func testLocker(t *testing.T, pemKey string) purser.Locker {
	t.Helper()
	lck, err := config.CofferKey(pemKey).Locker()
	require.NoError(t, err)
	return lck
}

// liveKeyRow builds a non-retired coffer_keys row for ns with shibboleth sealed by lck.
func liveKeyRow(t *testing.T, ns string, lck purser.Locker) *models.CofferKey {
	t.Helper()
	row, err := coffer.NewCofferKeyRow(ns, lck)
	require.NoError(t, err)
	return row
}

// defaultTestConfig is a single-key [config.CofferConfig] for keyring unit tests.
func defaultTestConfig() config.CofferConfig {
	return config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"": config.CofferKey(conftest.TestCofferDefaultPEM),
		},
	}
}

// mockStoreWithKeys wires List/Retrieve coffer key hooks for the given live rows.
func mockStoreWithKeys(t *testing.T, rows ...*models.CofferKey) *mock.Store {
	t.Helper()
	st, err := mock.Open(nil)
	require.NoError(t, err)
	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return append([]*models.CofferKey(nil), rows...), nil
	}
	st.OnRetrieveCofferKey = func(_ context.Context, keyID []byte) (*models.CofferKey, error) {
		for _, row := range rows {
			if string(row.KeyID) == string(keyID) {
				return row, nil
			}
		}
		return nil, endeavorerrs.ErrNotFound
	}
	return st
}

// newRetireMockTxn builds a mock transaction for retire tests (read-only or write).
func newRetireMockTxn(readonly bool) *mock.Tx {
	opts := &sql.TxOptions{ReadOnly: readonly, Isolation: sql.LevelReadCommitted}
	tx := mock.NewTx(opts)
	if !readonly {
		tx.OnLockCofferTables = func() error { return nil }
	}
	return tx
}
