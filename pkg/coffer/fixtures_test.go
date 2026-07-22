package coffer_test

// Shared test fixtures for coffer unit tests.

import (
	"bytes"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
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

// openMockStore opens the storev2 mock wrapper and backend callbacks.
func openMockStore(t *testing.T) (*store.Store, *mock.Store) {
	t.Helper()
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	return st, backend
}

// mockStoreWithKeys wires List/Retrieve/Create coffer key hooks for the given live rows.
func mockStoreWithKeys(t *testing.T, rows ...*models.CofferKey) coffer.CofferStore {
	t.Helper()
	st, backend := openMockStore(t)
	live := append([]*models.CofferKey(nil), rows...)
	wireMockCofferKeys(backend, &live)
	return st
}

// wireMockKeys sets List/Retrieve/Create key hooks to serve live rows for every namespace in cfg.
func wireMockKeys(t testing.TB, m *mock.Store, cfg config.CofferConfig) {
	t.Helper()
	if m == nil {
		t.Fatal("wireMockKeys: nil mock store")
		return
	}

	rows := make([]*models.CofferKey, 0, len(cfg.Keys))
	for ns, ck := range cfg.Keys {
		lck, err := ck.Locker()
		if err != nil {
			t.Fatalf("wireMockKeys: %q: %v", ns, err)
		}
		row, err := coffer.NewCofferKeyRow(ns, lck)
		if err != nil {
			t.Fatalf("wireMockKeys: %q: %v", ns, err)
		}
		rows = append(rows, row)
	}

	wireMockCofferKeys(m, &rows)
}

// wireMockCofferKeys wires coffer key callbacks backed by the mutable live slice.
func wireMockCofferKeys(m *mock.Store, live *[]*models.CofferKey) {
	m.OnListCofferKeys = func(filter.ListFilter) (tidal.Cursor[*models.CofferKey], error) {
		out := make([]*models.CofferKey, 0, len(*live))
		for _, r := range *live {
			out = append(out, cloneCofferKey(r))
		}
		return mock.SliceCursor(out), nil
	}
	m.OnRetrieveCofferKey = func(keyID []byte) (*models.CofferKey, error) {
		for _, r := range *live {
			if bytes.Equal(r.KeyID, keyID) {
				return cloneCofferKey(r), nil
			}
		}
		return nil, errors.TidalErrNotFound
	}
	m.OnCreateCofferKey = func(row *models.CofferKey) (sql.Result, error) {
		*live = append(*live, cloneCofferKey(row))
		return nil, nil
	}
}

// cloneCofferKey returns a defensive copy of row so wired callbacks cannot mutate it.
func cloneCofferKey(row *models.CofferKey) *models.CofferKey {
	if row == nil {
		return nil
	}
	out := *row
	out.KeyID = append([]byte(nil), row.KeyID...)
	out.Shibboleth = append([]byte(nil), row.Shibboleth...)
	return &out
}
