package coffer

// Keyring construction and startup verification for coffer at-rest encryption.

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"

	cofferconst "go.rtnl.ai/endeavor/pkg/coffer/const"
	"go.rtnl.ai/endeavor/pkg/coffer/namespace"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/purser"
	"go.rtnl.ai/x/purser/keyring/memring"
	"go.rtnl.ai/x/rlog"
)

//=============================================================================
// Keyring
//=============================================================================

// Keyring embeds [memring.Memring] for namespace-scoped locker lookup.
type Keyring struct {
	*memring.Memring
}

// OpenKeyring loads configured active keys, verifies or registers DB rows, and binds lockers.
func OpenKeyring(ctx context.Context, st CofferStore, cfg config.CofferConfig) (*Keyring, error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "coffer.OpenKeyring")
	var err error
	defer func() { end("opened coffer keyring", err) }()

	if st == nil {
		return nil, ErrNilStore
	}

	cfgByNS := make(map[string]purser.Locker, len(cfg.Keys))
	for ns, ck := range cfg.Keys {
		var lck purser.Locker
		if lck, err = ck.Locker(); err != nil {
			return nil, err
		}
		cfgByNS[ns] = lck
	}

	rows, err := st.ListCofferKeys(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: list keys: %w", ErrInit, err)
	}
	live := liveCofferKeysByNamespace(rows)

	mem := memring.New()
	for ns, lck := range cfgByNS {
		row := live[ns]
		if row == nil {
			if row, err = registerCofferKey(ctx, st, ns, lck); err != nil {
				return nil, fmt.Errorf("%w: register namespace %q: %w", ErrInit, ns, err)
			}
			live[ns] = row
		} else if !bytes.Equal(row.KeyID, lck.KeyID()) {
			return nil, fmt.Errorf("%w: namespace %q key id mismatch; run 'endeavor coffer retire' to rotate", ErrActiveSetMismatch, ns)
		}

		if err = verifyKeyRow(ns, lck, row); err != nil {
			return nil, err
		}
		if err = verifyShibboleth(lck, row); err != nil {
			return nil, err
		}

		if ns == namespace.Default {
			if err = mem.SetDefault(lck); err != nil {
				return nil, fmt.Errorf("%w: set default: %w", ErrInit, err)
			}
		} else if err = mem.Bind(ns, lck); err != nil {
			return nil, fmt.Errorf("%w: bind %q: %w", ErrInit, ns, err)
		}
	}

	for ns := range live {
		if _, ok := cfgByNS[ns]; !ok {
			return nil, fmt.Errorf("%w: namespace %q not in config", ErrActiveSetMismatch, ns)
		}
	}

	return &Keyring{Memring: mem}, nil
}

//=============================================================================
// Coffer key row helpers (shared by retire, operator, and test seeders)
//=============================================================================

// NewCofferKeyRow builds a live coffer_keys row for ns sealed with lck.
func NewCofferKeyRow(ns string, lck purser.Locker) (*models.CofferKey, error) {
	shibb, err := sealShibboleth(lck)
	if err != nil {
		return nil, err
	}

	return &models.CofferKey{
		KeyID:         append([]byte(nil), lck.KeyID()...),
		Namespace:     ns,
		LockerEdition: lck.Edition(),
		Shibboleth:    shibb,
		Active:        true,
	}, nil
}

// registerCofferKey inserts a live coffer_keys row for ns when none exists yet.
func registerCofferKey(ctx context.Context, st CofferStore, ns string, lck purser.Locker) (*models.CofferKey, error) {
	row, err := NewCofferKeyRow(ns, lck)
	if err != nil {
		return nil, err
	}

	rlog.InfoAttrs(ctx, "coffer: registered key at startup",
		slog.String("namespace", ns),
		slog.String("key_id", fmt.Sprintf("%x", row.KeyID)),
	)

	if err = st.CreateCofferKey(ctx, row); err != nil {
		return nil, err
	}
	return row, nil
}

// sealShibboleth seals the startup proof plaintext with lck.
func sealShibboleth(lck purser.Locker) ([]byte, error) {
	return lck.Seal(cofferconst.ShibbolethNS, []byte(cofferconst.ShibbolethPlain))
}

// verifyShibboleth proves row.Shibboleth opens with lck and decrypts to the constant.
func verifyShibboleth(lck purser.Locker, row *models.CofferKey) error {
	plain, err := lck.Open(cofferconst.ShibbolethNS, row.Shibboleth)
	defer zero(plain)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrShibbolethFailed, err)
	}
	if !bytes.Equal(plain, []byte(cofferconst.ShibbolethPlain)) {
		return ErrShibbolethFailed
	}
	return nil
}

// liveCofferKeysByNamespace maps each namespace to its live coffer_keys row.
func liveCofferKeysByNamespace(rows []*models.CofferKey) map[string]*models.CofferKey {
	live := make(map[string]*models.CofferKey)
	for _, row := range rows {
		if !row.Retired.IsZero() || !row.Active {
			continue
		}
		live[row.Namespace] = row
	}
	return live
}

// verifyKeyRow checks namespace and edition for a live row.
func verifyKeyRow(ns string, lck purser.Locker, row *models.CofferKey) error {
	if !row.Retired.IsZero() || !row.Active {
		return fmt.Errorf("%w: key %x", ErrKeyRetired, row.KeyID)
	}
	if row.Namespace != ns {
		return fmt.Errorf("%w: config %q row %q", ErrKeyNamespaceMismatch, ns, row.Namespace)
	}
	if row.LockerEdition != lck.Edition() {
		return fmt.Errorf("%w: want %q got %q", ErrKeyEditionMismatch, lck.Edition(), row.LockerEdition)
	}
	return nil
}
