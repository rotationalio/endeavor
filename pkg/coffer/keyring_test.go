package coffer_test

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	merrs "go.rtnl.ai/endeavor/pkg/errors"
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

// TestOpenKeyring_BootstrapAddsNextGen verifies cfg may add exactly max+1.
func TestOpenKeyring_BootstrapAddsNextGen(t *testing.T) {
	st := openMock(t)

	// Gen 1 already on disk; cfg also names gen 2.
	row1 := rowFromPasswordHex(t, 1, testPasswordHex(t))
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(testPasswordHex(t)),
		2: config.CofferPassword(conftest.TestCofferKey2Hex),
	}}

	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return []*models.CofferKey{row1}, nil
	}
	var created *models.CofferKey
	st.OnCreateCofferKey = func(_ context.Context, row *models.CofferKey) error {
		created = row
		return nil
	}

	kr, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.NoError(t, err)
	require.NotNil(t, kr)

	// Bootstrap inserted generation 2 and made it active.
	require.NotNil(t, created)
	require.Equal(t, 2, created.Generation)
	st.AssertCalls(t, "CreateCofferKey", 1)
	require.Equal(t, created.KeyID, kr.Active().KeyID())
}

// TestOpenKeyring_LiveMissingFromCfg rejects cfg that omits a live generation.
func TestOpenKeyring_LiveMissingFromCfg(t *testing.T) {
	st := openMock(t)
	row1 := rowFromPasswordHex(t, 1, testPasswordHex(t))

	// Cfg only names gen 2 while gen 1 is still live in the DB.
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		2: config.CofferPassword(conftest.TestCofferKey2Hex),
	}}

	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return []*models.CofferKey{row1}, nil
	}

	_, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.ErrorIs(t, err, coffer.ErrLiveGenMissingInCfg)
}

// TestOpenKeyring_TooManyNewKeys rejects more than one bootstrap generation.
func TestOpenKeyring_TooManyNewKeys(t *testing.T) {
	st := openMock(t)
	row1 := rowFromPasswordHex(t, 1, testPasswordHex(t))

	// Cfg asks for gens 1–3 but only gen 1 exists.
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(testPasswordHex(t)),
		2: config.CofferPassword(conftest.TestCofferKey2Hex),
		3: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}}

	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return []*models.CofferKey{row1}, nil
	}

	_, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.ErrorIs(t, err, coffer.ErrCfgKeysMismatch)
}

// TestOpenKeyring_BootstrapWrongGen rejects skipping the next generation.
func TestOpenKeyring_BootstrapWrongGen(t *testing.T) {
	st := openMock(t)
	row1 := rowFromPasswordHex(t, 1, testPasswordHex(t))

	// Cfg jumps to gen 3 instead of max+1 (2).
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(testPasswordHex(t)),
		3: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
	}}

	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return []*models.CofferKey{row1}, nil
	}

	_, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.ErrorIs(t, err, coffer.ErrBootstrapNotAllowed)
}

// TestOpenKeyring_BootstrapMaxAllIncludesRetired uses maxAll across retired rows.
func TestOpenKeyring_BootstrapMaxAllIncludesRetired(t *testing.T) {
	st := openMock(t)
	row1 := rowFromPasswordHex(t, 1, testPasswordHex(t))
	row1.Retired = sql.NullTime{Valid: true, Time: row1.Created}

	// Only gen 1 in cfg; row is retired so no live gens match.
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(testPasswordHex(t)),
	}}

	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return []*models.CofferKey{row1}, nil
	}

	_, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.ErrorIs(t, err, coffer.ErrBootstrapNotAllowed)
}

// TestOpenKeyring_PasswordDecodeError returns [ErrPasswordDecode] for bad hex.
func TestOpenKeyring_PasswordDecodeError(t *testing.T) {
	st := openMock(t)
	row1 := rowFromPasswordHex(t, 1, testPasswordHex(t))
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword("not-hex"),
	}}

	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return []*models.CofferKey{row1}, nil
	}

	_, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.ErrorIs(t, err, coffer.ErrPasswordDecode)
}

// TestOpenKeyring_UnsupportedLockerSchema_InDB rejects unknown locker schemas.
func TestOpenKeyring_UnsupportedLockerSchema_InDB(t *testing.T) {
	st := openMock(t)
	row1 := rowFromPasswordHex(t, 1, testPasswordHex(t))
	row1.Locker = "v0" // we'll never have a v0 locker in production
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(testPasswordHex(t)),
	}}

	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return []*models.CofferKey{row1}, nil
	}

	_, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.ErrorIs(t, err, coffer.ErrUnsupportedLockerSchema)
}

// TestOpenKeyring_RaceRecovery_Verifies reuses a row inserted by a peer process.
func TestOpenKeyring_RaceRecovery_Verifies(t *testing.T) {
	ch := rtesting.NewCapturingTestHandler(t)
	prev := rlog.Default()
	rlog.SetDefault(rlog.New(slog.New(ch)))
	t.Cleanup(func() { rlog.SetDefault(prev) })

	st := openMock(t)
	existing := rowFromPasswordHex(t, 1, testPasswordHex(t))
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(testPasswordHex(t)),
	}}

	// Empty table triggers bootstrap; insert races with a peer.
	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) { return nil, nil }
	st.OnCreateCofferKey = func(context.Context, *models.CofferKey) error {
		return merrs.ErrAlreadyExists
	}

	// Load the row the peer inserted and verify password against it.
	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return existing, nil
	}

	_, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.NoError(t, err)

	var found bool
	for _, rec := range ch.Records() {
		if rec.Level == slog.LevelWarn && rec.Message == "coffer key bootstrap race recovered" {
			found = true
			break
		}
	}
	require.True(t, found, "expected WARN log: coffer key bootstrap race recovered")
}

// TestOpenKeyring_EmptyTable_BootstrapsGen1 pins the first-run contract:
// when coffer_keys is empty and cfg names generation 1, [coffer.OpenKeyring]
// must auto-bootstrap a row for that generation rather than refuse to start.
func TestOpenKeyring_EmptyTable_BootstrapsGen1(t *testing.T) {
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{1: config.CofferPassword(testPasswordHex(t))}}

	st := openMock(t)

	// No rows yet; OpenKeyring must insert gen 1.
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
	row := rowFromPasswordHex(t, 1, testPasswordHex(t))
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{1: config.CofferPassword(testPasswordHex(t))}}

	// Row already matches cfg; no insert should run.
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
	row := rowFromPasswordHex(t, 1, testPasswordHex(t))

	// Password does not match the row we built from testdata.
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
	row1 := rowFromPasswordHex(t, 1, testPasswordHex(t))
	row1.Retired = sql.NullTime{Valid: true, Time: row1.Created}
	row2 := rowFromPasswordHex(t, 2, conftest.TestCofferKey2Hex)

	// Cfg only needs gen 2; retired gen 1 may stay in the DB.
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{2: config.CofferPassword(conftest.TestCofferKey2Hex)}}
	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return []*models.CofferKey{row1, row2}, nil
	}

	kr, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.NoError(t, err)

	// Retired gen 1 locker is not registered for routing.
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

	// Empty table forces bootstrap on first open.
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

// TestOpenKeyring_RaceRecovery_RetrieveFails verifies bootstrap race recovery
// when CreateCofferKey returns ErrAlreadyExists but RetrieveCofferKey fails.
func TestOpenKeyring_RaceRecovery_RetrieveFails(t *testing.T) {
	st := openMock(t)
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(testPasswordHex(t)),
	}}

	// Empty table triggers bootstrap; insert races with a peer.
	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) { return nil, nil }
	st.OnCreateCofferKey = func(context.Context, *models.CofferKey) error {
		return merrs.ErrAlreadyExists
	}
	retrieveErr := errors.New("retrieve failed")
	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return nil, retrieveErr
	}

	_, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.ErrorIs(t, err, coffer.ErrBootstrapRace)
	require.ErrorIs(t, err, retrieveErr)
}

// TestOpenKeyring_RaceRecovery_WrongPassword verifies bootstrap race recovery
// when the existing row was derived from a different password.
func TestOpenKeyring_RaceRecovery_WrongPassword(t *testing.T) {
	st := openMock(t)
	existing := rowFromPasswordHex(t, 1, testPasswordHex(t))

	// Cfg password does not match the row the peer inserted.
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword("aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"),
	}}

	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) { return nil, nil }
	st.OnCreateCofferKey = func(context.Context, *models.CofferKey) error {
		return merrs.ErrAlreadyExists
	}
	st.OnRetrieveCofferKey = func(context.Context, int) (*models.CofferKey, error) {
		return existing, nil
	}

	_, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.ErrorIs(t, err, coffer.ErrKeyIDMismatch)
}

// TestOpenKeyring_BootstrapInsertGenericError verifies a non-AlreadyExists
// CreateCofferKey failure surfaces ErrBootstrapInsert.
func TestOpenKeyring_BootstrapInsertGenericError(t *testing.T) {
	st := openMock(t)
	row1 := rowFromPasswordHex(t, 1, testPasswordHex(t))
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(testPasswordHex(t)),
		2: config.CofferPassword(conftest.TestCofferKey2Hex),
	}}

	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return []*models.CofferKey{row1}, nil
	}
	insertErr := errors.New("insert failed")
	st.OnCreateCofferKey = func(context.Context, *models.CofferKey) error {
		return insertErr
	}

	_, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.ErrorIs(t, err, coffer.ErrBootstrapInsert)
	require.ErrorIs(t, err, insertErr)
}

// TestOpenKeyring_BootstrapNonMonotonic verifies cfg cannot skip the required
// bootstrap generation when a higher retired generation raises maxAll.
func TestOpenKeyring_BootstrapNonMonotonic(t *testing.T) {
	st := openMock(t)
	row2 := rowFromPasswordHex(t, 2, conftest.TestCofferKey2Hex)
	row5 := rowFromPasswordHex(t, 5, "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa")
	row5.Retired = sql.NullTime{Valid: true, Time: row5.Created}

	// Only gen 2 is live; maxAll is 5 so bootstrap must be 6, not 7.
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		2: config.CofferPassword(conftest.TestCofferKey2Hex),
		7: config.CofferPassword(testPasswordHex(t)),
	}}

	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return []*models.CofferKey{row2, row5}, nil
	}

	_, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.ErrorIs(t, err, coffer.ErrBootstrapNotAllowed)
}

// TestOpenKeyring_ListCofferKeysFailure verifies ListCofferKeys errors wrap
// ErrKeyringList.
func TestOpenKeyring_ListCofferKeysFailure(t *testing.T) {
	st := openMock(t)
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(testPasswordHex(t)),
	}}
	listErr := errors.New("list failed")
	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return nil, listErr
	}

	_, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.ErrorIs(t, err, coffer.ErrKeyringList)
	require.ErrorIs(t, err, listErr)
}

// TestOpenKeyring_EmptyCfg_HasNoActive returns ErrActiveGenMissing when no
// keys are configured and no active locker can be selected.
func TestOpenKeyring_EmptyCfg_HasNoActive(t *testing.T) {
	st := openMock(t)
	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) { return nil, nil }

	_, err := coffer.OpenKeyring(context.Background(), st, config.CofferConfig{})
	require.ErrorIs(t, err, coffer.ErrActiveGenMissing)
}

// TestOpenKeyring_ActiveExcludedFromOthers verifies gen 1 remains routable
// while gen 2 is active after bootstrap (active is not duplicated as an other).
func TestOpenKeyring_ActiveExcludedFromOthers(t *testing.T) {
	st := openMock(t)
	row1 := rowFromPasswordHex(t, 1, testPasswordHex(t))
	cfg := config.CofferConfig{Keys: map[int]config.CofferPassword{
		1: config.CofferPassword(testPasswordHex(t)),
		2: config.CofferPassword(conftest.TestCofferKey2Hex),
	}}

	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return []*models.CofferKey{row1}, nil
	}
	var created *models.CofferKey
	st.OnCreateCofferKey = func(_ context.Context, row *models.CofferKey) error {
		created = row
		return nil
	}

	kr, err := coffer.OpenKeyring(context.Background(), st, cfg)
	require.NoError(t, err)

	// Gen 2 is active; gen 1 is still registered for decrypt routing.
	require.NotNil(t, created)
	require.Equal(t, 2, created.Generation)
	require.Equal(t, created.KeyID, kr.Active().KeyID())
	require.NotEqual(t, row1.KeyID, kr.Active().KeyID())

	lck, ok := kr.Lookup(row1.KeyID)
	require.True(t, ok)
	require.Equal(t, row1.KeyID, lck.KeyID())
}
