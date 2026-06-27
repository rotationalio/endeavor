package coffer

// Keyring construction and startup verification for coffer at-rest encryption.

import (
	"bytes"
	"context"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/x/purser"
	"go.rtnl.ai/x/purser/keyring/memring"
)

//=============================================================================
// Keyring
//=============================================================================

// Keyring embeds [memring.Memring] for namespace-scoped locker lookup.
type Keyring struct {
	*memring.Memring
}

// OpenKeyring loads configured active keys, verifies DB rows, and binds lockers.
func OpenKeyring(ctx context.Context, st CofferStore, cfg config.CofferConfig) (*Keyring, error) {
	ctx, _, end := teltrace.StartSpan(ctx, tracer, "coffer.OpenKeyring")
	var err error
	defer func() { end("opened coffer keyring", err) }()

	if st == nil {
		return nil, ErrNilStore
	}

	// Build a map of namespaces to lockers and a map of namespaces to key IDs.
	cfgByNS := make(map[string]purser.Locker, len(cfg.Keys))
	cfgKeyByNS := make(map[string][]byte, len(cfg.Keys))
	for ns, ck := range cfg.Keys {
		var lck purser.Locker
		if lck, err = ck.Locker(); err != nil {
			return nil, err
		}
		cfgByNS[ns] = lck
		cfgKeyByNS[ns] = append([]byte(nil), lck.KeyID()...)
	}

	// List all live key rows from the database and validate them against the config.
	rows, err := st.ListCofferKeys(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: list keys: %w", ErrInit, err)
	}
	live := liveCofferKeysByNamespace(rows)
	if err = compareActiveSets(cfgKeyByNS, live); err != nil {
		return nil, err
	}

	// Build a memory-backed keyring and bind each namespace to its locker.
	mem := memring.New()
	for ns, lck := range cfgByNS {
		row := live[ns]
		if row == nil {
			return nil, fmt.Errorf("%w: namespace %q", ErrKeyNotRegistered, ns)
		}

		// Verify the namespace and edition match the live DB row and that the
		// shibboleth can be opened with the locker.
		if err = verifyKeyRow(ns, lck, row); err != nil {
			return nil, err
		}
		if err = verifyShibboleth(lck, row); err != nil {
			return nil, err
		}

		// Bind the default namespace to the default locker; all others to their
		// locker.
		if ns == DefaultNamespace {
			if err = mem.SetDefault(lck); err != nil {
				return nil, fmt.Errorf("%w: set default: %w", ErrInit, err)
			}
		} else {
			if err = mem.Bind(ns, lck); err != nil {
				return nil, fmt.Errorf("%w: bind %q: %w", ErrInit, ns, err)
			}
		}
	}

	return &Keyring{Memring: mem}, nil
}

//=============================================================================
// Coffer key row helpers (shared by retire, operator, and test seeders)
//=============================================================================

// NewCofferKeyRow builds a live coffer_keys row for ns sealed with lck.
func NewCofferKeyRow(ns string, lck purser.Locker) (*models.CofferKey, error) {
	// Seal the shibboleth proof with the locker so we can store the ciphertext
	// on the coffer_keys row.
	shibb, err := sealShibboleth(lck)
	if err != nil {
		return nil, err
	}

	// Build the row with the sealed shibboleth proof.
	return &models.CofferKey{
		KeyID:         append([]byte(nil), lck.KeyID()...),
		Namespace:     ns,
		LockerEdition: lck.Edition(),
		Shibboleth:    shibb,
		Active:        true,
	}, nil
}

// Shibboleth values prove that a configured locker can both seal and open the
// constant pair (namespace, plaintext) stored on every coffer_keys row.
//
// ****** DO NOT CHANGE THESE VALUES! ******
// ****** DO NOT CHANGE THESE VALUES! ******
// ****** DO NOT CHANGE THESE VALUES! ******
// ****** DO NOT CHANGE THESE VALUES! ******
// ****** DO NOT CHANGE THESE VALUES! ******
const (
	shibbolethNS    = "_endeavor_coffer_shibboleth_namespace-72386cc"
	shibbolethPlain = "shibboleth_plaintext-72386cc"
)

// sealShibboleth seals the startup proof plaintext with lck.
func sealShibboleth(lck purser.Locker) ([]byte, error) {
	return lck.Seal(shibbolethNS, []byte(shibbolethPlain))
}

// verifyShibboleth proves row.Shibboleth opens with lck and decrypts to the constant.
func verifyShibboleth(lck purser.Locker, row *models.CofferKey) error {
	plain, err := lck.Open(shibbolethNS, row.Shibboleth)
	defer zero(plain)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrShibbolethFailed, err)
	}
	if !bytes.Equal(plain, []byte(shibbolethPlain)) {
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

// compareActiveSets ensures config namespaces match live DB rows by key id.
func compareActiveSets(cfg map[string][]byte, live map[string]*models.CofferKey) error {
	if len(cfg) != len(live) {
		return fmt.Errorf("%w: config has %d active keys, database has %d", ErrActiveSetMismatch, len(cfg), len(live))
	}

	// Every configured namespace must have a live DB row by key id.
	for ns, wantID := range cfg {
		row, ok := live[ns]
		if !ok {
			return fmt.Errorf("%w: namespace %q missing in database", ErrActiveSetMismatch, ns)
		}
		if !bytes.Equal(row.KeyID, wantID) {
			return fmt.Errorf("%w: namespace %q key id mismatch", ErrActiveSetMismatch, ns)
		}
	}

	// Every live DB row must have a corresponding namespace in the config.
	for ns := range live {
		if _, ok := cfg[ns]; !ok {
			return fmt.Errorf("%w: namespace %q not in config", ErrActiveSetMismatch, ns)
		}
	}
	return nil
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
