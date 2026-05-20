package coffer_test

// Test fixtures: v1 key material from pkg/coffer/testdata/material JSON vectors,
// mock store wiring, and in-memory keyring setup for unit tests.

import (
	"context"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	cofferv1 "go.rtnl.ai/endeavor/pkg/coffer/v1"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	merrs "go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/purser"
	perrors "go.rtnl.ai/x/purser/errors"
	"go.rtnl.ai/x/purser/hold"
	"go.rtnl.ai/x/purser/keyring"
	"go.rtnl.ai/x/purser/keyring/memring"
)

//=============================================================================
// Material testdata fixtures
//=============================================================================

// testDeriveParams is the Argon2id profile stored in committed testdata; it is
// intentionally lighter than [keyring.MemoryConstrainedParams] used in production.
var testDeriveParams = keyring.Params{Iterations: 1, MemoryKiB: 32, Threads: 1}

// materialVector is the JSON on-disk shape under testdata/material/<password_hex>.json.
type materialVector struct {
	PasswordHex  string          `json:"password_hex"`
	SaltHex      string          `json:"salt_hex"`
	DeriveParams json.RawMessage `json:"derive_params"`
	KeyIDHex     string          `json:"key_id_hex"`
}

var (
	testMaterialCache sync.Map
	testdataOnce      sync.Once
	testdataMaterial  string
	testdataWriteMu   sync.Mutex
)

// testdataMaterialDir returns the absolute path to pkg/coffer/testdata/material.
func testdataMaterialDir() string {
	testdataOnce.Do(func() {
		_, file, _, ok := runtime.Caller(0)
		if !ok {
			panic("coffer_test: could not locate testdata directory")
		}
		testdataMaterial = filepath.Join(filepath.Dir(file), "testdata", "material")
	})
	return testdataMaterial
}

// materialVectorPath returns the fixture file path for password hex pwHex.
func materialVectorPath(pwHex string) string {
	return filepath.Join(testdataMaterialDir(), pwHex+".json")
}

// loadMaterialVector reads the fixture for pwHex, or derives and writes it when missing.
func loadMaterialVector(t *testing.T, pwHex string) materialVector {
	t.Helper()
	path := materialVectorPath(pwHex)
	b, err := os.ReadFile(path)
	if err != nil {
		if !os.IsNotExist(err) {
			require.NoError(t, err)
		}

		testdataWriteMu.Lock()
		defer testdataWriteMu.Unlock()

		// Another parallel test may have written the file while we waited.
		if b, err = os.ReadFile(path); err == nil {
			var vec materialVector
			require.NoError(t, json.Unmarshal(b, &vec))
			require.Equal(t, pwHex, vec.PasswordHex)
			return vec
		}

		vec := generateMaterialVector(t, pwHex)
		require.NoError(t, os.MkdirAll(testdataMaterialDir(), 0o755))
		b, err = json.MarshalIndent(vec, "", "  ")
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(path, b, 0o644))
		t.Logf("wrote missing testdata fixture %s", path)
		return vec
	}

	var vec materialVector
	require.NoError(t, json.Unmarshal(b, &vec))
	require.Equal(t, pwHex, vec.PasswordHex)
	return vec
}

// generateMaterialVector derives a new fixture for pwHex using [testDeriveParams].
func generateMaterialVector(t *testing.T, pwHex string) materialVector {
	t.Helper()
	pw, err := hex.DecodeString(pwHex)
	require.NoError(t, err)
	defer purser.Zero(pw)

	salt, err := keyring.RandSalt()
	require.NoError(t, err)

	lck, err := cofferv1.Derive(pw, salt, testDeriveParams)
	require.NoError(t, err)

	raw, err := cofferv1.MarshalParams(testDeriveParams)
	require.NoError(t, err)

	return materialVector{
		PasswordHex:  pwHex,
		SaltHex:      hex.EncodeToString(salt),
		DeriveParams: raw,
		KeyIDHex:     hex.EncodeToString(lck.KeyID()),
	}
}

// materialFromVector rebuilds [cofferv1.MaterialV1] from a loaded fixture.
func materialFromVector(t *testing.T, vec materialVector) cofferv1.MaterialV1 {
	t.Helper()
	pw, err := hex.DecodeString(vec.PasswordHex)
	require.NoError(t, err)
	defer purser.Zero(pw)

	salt, err := hex.DecodeString(vec.SaltHex)
	require.NoError(t, err)

	lck, err := cofferv1.DeriveFromRaw(pw, salt, vec.DeriveParams)
	require.NoError(t, err)

	params, err := cofferv1.UnmarshalParams(vec.DeriveParams)
	require.NoError(t, err)

	require.Equal(t, vec.KeyIDHex, hex.EncodeToString(lck.KeyID()))

	return cofferv1.MaterialV1{
		Locker:       lck,
		Salt:         salt,
		Params:       params,
		DeriveParams: append(json.RawMessage(nil), vec.DeriveParams...),
	}
}

// cachedMaterial returns v1 material for pwHex, loading or generating testdata once per process.
func cachedMaterial(t *testing.T, pwHex string) cofferv1.MaterialV1 {
	t.Helper()
	if v, ok := testMaterialCache.Load(pwHex); ok {
		return v.(cofferv1.MaterialV1)
	}
	vec := loadMaterialVector(t, pwHex)
	material := materialFromVector(t, vec)
	actual, _ := testMaterialCache.LoadOrStore(pwHex, material)
	return actual.(cofferv1.MaterialV1)
}

//=============================================================================
// Store and keyring test helpers
//=============================================================================

// gen2PasswordHex is a second 32-byte hex password used when tests need two cfg keys.
const gen2PasswordHex = "fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210"

// testPasswordHex returns the shared coffer password hex from [conftest.TestCofferKeyHex].
func testPasswordHex(t *testing.T) string {
	t.Helper()
	return conftest.TestCofferKeyHex
}

// testPassword decodes [testPasswordHex] into raw password bytes.
func testPassword(t *testing.T) []byte {
	t.Helper()
	b, err := hex.DecodeString(testPasswordHex(t))
	require.NoError(t, err)
	return b
}

// rowFromMaterial builds a [models.CofferKey] row for generation gen.
func rowFromMaterial(t *testing.T, gen int, material cofferv1.MaterialV1) *models.CofferKey {
	t.Helper()
	return &models.CofferKey{
		Generation:   gen,
		Locker:       cofferv1.Name,
		KeyID:        append([]byte(nil), material.Locker.KeyID()...),
		Salt:         append([]byte(nil), material.Salt...),
		DeriveParams: append([]byte(nil), material.DeriveParams...),
		Retired:      sql.NullTime{},
	}
}

// rowFromPasswordHex builds a coffer_keys row for gen using material for pwHex.
func rowFromPasswordHex(t *testing.T, gen int, pwHex string) *models.CofferKey {
	t.Helper()
	return rowFromMaterial(t, gen, cachedMaterial(t, pwHex))
}

// openMock opens a fresh in-memory [mock.Store].
func openMock(t *testing.T) *mock.Store {
	t.Helper()
	st, err := mock.Open(nil)
	require.NoError(t, err)
	return st
}

// wireMockSecretsMemHold routes [mock.Store] secret callbacks through [hold.MemHold].
func wireMockSecretsMemHold(t *testing.T, st *mock.Store) {
	t.Helper()
	mh, err := hold.NewMemHold(coffer.ULIDIdentifier{})
	require.NoError(t, err)

	st.OnCreateSecret = func(ctx context.Context, row *models.CofferSecret) error {
		return mh.CreateWithIdentifier(ctx, row.Namespace, row.ID.String(), row.Ciphertext)
	}
	st.OnRetrieveSecret = func(ctx context.Context, ns string, id ulid.ULID) (*models.CofferSecret, error) {
		ct, err := mh.Get(ctx, ns, id.String())
		if err != nil {
			if errors.Is(err, perrors.ErrNotFound) {
				return nil, merrs.ErrNotFound
			}
			return nil, err
		}
		return &models.CofferSecret{Namespace: ns, ID: id, Ciphertext: ct}, nil
	}
}

// setupKeyring builds a [coffer.Keyring] over memring with one locker per generation in gens.
// The last entry in gens is the active write key. Returned maps index generation to key id and locker.
func setupKeyring(t *testing.T, gens ...int) (*coffer.Keyring, map[int][]byte, map[int]purser.Locker) {
	t.Helper()
	pwHex := testPasswordHex(t)
	activeMaterial := cachedMaterial(t, pwHex)
	lck := activeMaterial.Locker

	var others []purser.Locker
	kids := make(map[int][]byte)
	lockers := make(map[int]purser.Locker)
	for i, g := range gens {
		if i == len(gens)-1 {
			kids[g] = append([]byte(nil), lck.KeyID()...)
			lockers[g] = lck
			continue
		}

		pw2 := append([]byte(nil), testPassword(t)...)
		pw2[0] ^= byte(g) // distinct password per generation → distinct key id
		pw2Hex := hex.EncodeToString(pw2)
		material := cachedMaterial(t, pw2Hex)
		purser.Zero(pw2)
		l2 := material.Locker
		others = append(others, l2)
		kids[g] = append([]byte(nil), l2.KeyID()...)
		lockers[g] = l2
	}

	activeGen := gens[len(gens)-1]
	kids[activeGen] = append([]byte(nil), lck.KeyID()...)
	lockers[activeGen] = lck

	m, err := memring.New(lck, others...)
	require.NoError(t, err)
	return coffer.NewFromMemring(m), kids, lockers
}
