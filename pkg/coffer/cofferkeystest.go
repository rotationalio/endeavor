package coffer

// Test helpers for seeding coffer_keys rows against real or mock stores. Every
// exported entry point in this file requires a [testing.TB] so production code
// cannot reach this seeding logic.

import (
	"bytes"
	"context"
	"testing"

	"go.rtnl.ai/endeavor/pkg/config"
	endeavorerrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	models "go.rtnl.ai/endeavor/pkg/store/models/v1"
)

// SeedKeys inserts a live coffer_keys row for every namespace in cfg, skipping
// namespaces that already have a matching live row. Use for Postgres integration
// tests that need real key rows persisted before [server.New] runs [Init].
func SeedKeys(t testing.TB, ctx context.Context, st store.CofferStore, cfg config.CofferConfig) {
	t.Helper()
	if st == nil {
		t.Fatal("coffer.SeedKeys: nil store")
	}

	rows, err := st.ListCofferKeys(ctx)
	if err != nil {
		t.Fatalf("coffer.SeedKeys: list: %v", err)
	}
	have := make(map[string][]byte, len(rows))
	for _, row := range rows {
		if row.Retired.Valid {
			continue
		}
		have[row.Namespace] = row.KeyID
	}

	for ns, ck := range cfg.Keys {
		lck, err := ck.Locker()
		if err != nil {
			t.Fatalf("coffer.SeedKeys: %q: %v", ns, err)
		}
		if id, ok := have[ns]; ok && bytes.Equal(id, lck.KeyID()) {
			continue
		}
		row, err := NewCofferKeyRow(ns, lck)
		if err != nil {
			t.Fatalf("coffer.SeedKeys: %q: %v", ns, err)
		}
		if err = st.CreateCofferKey(ctx, row); err != nil {
			t.Fatalf("coffer.SeedKeys: %q: %v", ns, err)
		}
	}
}

// WireMockKeys sets [mock.Store.OnListCofferKeys] and [mock.Store.OnRetrieveCofferKey]
// to serve live rows for every namespace in cfg. Use for unit tests that exercise
// keyring and operator flows against a mock store.
func WireMockKeys(t testing.TB, m *mock.Store, cfg config.CofferConfig) {
	t.Helper()
	if m == nil {
		t.Fatal("coffer.WireMockKeys: nil mock store")
	}

	rows := make([]*models.CofferKey, 0, len(cfg.Keys))
	for ns, ck := range cfg.Keys {
		lck, err := ck.Locker()
		if err != nil {
			t.Fatalf("coffer.WireMockKeys: %q: %v", ns, err)
		}
		row, err := NewCofferKeyRow(ns, lck)
		if err != nil {
			t.Fatalf("coffer.WireMockKeys: %q: %v", ns, err)
		}
		rows = append(rows, row)
	}

	m.PatchCallbacks(func(m *mock.Store) {
		m.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
			out := make([]*models.CofferKey, 0, len(rows))
			for _, r := range rows {
				out = append(out, cloneCofferKey(r))
			}
			return out, nil
		}
		m.OnRetrieveCofferKey = func(_ context.Context, keyID []byte) (*models.CofferKey, error) {
			for _, r := range rows {
				if bytes.Equal(r.KeyID, keyID) {
					return cloneCofferKey(r), nil
				}
			}
			return nil, endeavorerrs.ErrNotFound
		}
	})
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
