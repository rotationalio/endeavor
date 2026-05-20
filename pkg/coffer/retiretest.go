package coffer

// Integration helper for Postgres store tests: multi-generation bootstrap,
// secret writes, and sequential key retirement against a live database.

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store"
	models "go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/x/purser"
)

const retireIntegrationNamespace = "coffer-retire-integration"

// secretsPerGeneration is how many rows are stored each time a new active key is added.
const secretsPerGeneration = 3

// retireIntegrationPasswords maps generation to the shared conftest hex passwords.
var retireIntegrationPasswords = map[int]config.CofferPassword{
	1: config.CofferPassword(conftest.TestCofferKeyHex),
	2: config.CofferPassword(conftest.TestCofferKey2Hex),
	3: config.CofferPassword(conftest.TestCofferKey3Hex),
}

// storedSecret records one secret written during the integration scenario.
type storedSecret struct {
	id    string
	plain []byte
}

// RunRetireKeyIntegration exercises bootstrap of three generations, three
// secrets per generation, retirement of the middle then oldest generation, and
// verifies all nine rows end under the active (third) key.
func RunRetireKeyIntegration(t *testing.T, st store.CofferStore) {
	t.Helper()
	ctx := context.Background()

	var (
		kr  *Keyring
		err error
		all []storedSecret
	)

	// Phase 1: generation 1 only — store three secrets.
	kr, err = OpenKeyring(ctx, st, cfgGenerations(1))
	require.NoError(t, err, "open keyring with generation 1")
	all = append(all, storeSecretsForGeneration(t, ctx, st, kr, 1)...)

	// Phase 2: add generation 2 — three more secrets.
	kr, err = OpenKeyring(ctx, st, cfgGenerations(1, 2))
	require.NoError(t, err, "open keyring with generations 1–2")
	all = append(all, storeSecretsForGeneration(t, ctx, st, kr, 2)...)

	// Phase 3: add generation 3 — three more secrets (nine total).
	kr, err = OpenKeyring(ctx, st, cfgGenerations(1, 2, 3))
	require.NoError(t, err, "open keyring with generations 1–3")
	all = append(all, storeSecretsForGeneration(t, ctx, st, kr, 3)...)

	require.Len(t, all, secretsPerGeneration*3, "expected nine secrets before retire")

	// Retire middle generation (2), then oldest (1); active remains generation 3.
	report2, err := Retire(ctx, st, kr, 2, DefaultRetireBatchLimit, false)
	require.NoError(t, err, "retire generation 2")
	require.True(t, report2.Retired)
	require.Equal(t, secretsPerGeneration, report2.ReEncrypted)

	report1, err := Retire(ctx, st, kr, 1, DefaultRetireBatchLimit, false)
	require.NoError(t, err, "retire generation 1")
	require.True(t, report1.Retired)
	require.Equal(t, secretsPerGeneration, report1.ReEncrypted)

	// Postconditions: generations 1 and 2 retired; all nine rows use generation 3.
	row1, err := st.RetrieveCofferKey(ctx, 1)
	require.NoError(t, err)
	require.True(t, row1.Retired.Valid, "generation 1 should be retired")

	row2, err := st.RetrieveCofferKey(ctx, 2)
	require.NoError(t, err)
	require.True(t, row2.Retired.Valid, "generation 2 should be retired")

	kr, err = OpenKeyring(ctx, st, cfgGenerations(3))
	require.NoError(t, err, "reopen keyring with only live generation 3")
	activeID := kr.Active().KeyID()

	ns := retireIntegrationNamespace
	n, err := st.CountSecrets(ctx, &models.CofferSecretCursor{Namespace: &ns})
	require.NoError(t, err)
	require.EqualValues(t, len(all), n, "namespace should hold all nine secrets")

	n, err = st.CountSecrets(ctx, &models.CofferSecretCursor{
		Namespace: &ns,
		KeyID:     activeID,
	})
	require.NoError(t, err)
	require.EqualValues(t, len(all), n, "all secrets should be sealed under generation 3")

	p, err := newPurser(st, kr)
	require.NoError(t, err)
	for _, sec := range all {
		got, rerr := p.Retrieve(ctx, retireIntegrationNamespace, sec.id)
		require.NoError(t, rerr, "retrieve %q", sec.id)
		require.Equal(t, sec.plain, got)
	}
}

// cfgGenerations builds a [config.CofferConfig] for the listed generations.
func cfgGenerations(gens ...int) config.CofferConfig {
	keys := make(map[int]config.CofferPassword, len(gens))
	for _, g := range gens {
		keys[g] = retireIntegrationPasswords[g]
	}
	return config.CofferConfig{Keys: keys}
}

// storeSecretsForGeneration seals secretsPerGeneration rows under the active key.
func storeSecretsForGeneration(t *testing.T, ctx context.Context, st store.CofferStore, kr *Keyring, gen int) []storedSecret {
	t.Helper()
	p, err := newPurser(st, kr)
	require.NoError(t, err)

	out := make([]storedSecret, 0, secretsPerGeneration)
	for i := range secretsPerGeneration {
		plain := []byte(fmt.Sprintf("g%d-s%d", gen, i))
		id, err := p.Store(ctx, retireIntegrationNamespace, plain)
		require.NoError(t, err, "store secret g%d-s%d", gen, i)
		out = append(out, storedSecret{id: id, plain: plain})
	}
	return out
}

// newPurser wires [SecretHold] and [purser.Purser] the same way as [Init].
func newPurser(st store.CofferStore, kr *Keyring) (purser.Purser, error) {
	h, err := NewSecretHold(st, KeyringResolver(kr))
	if err != nil {
		return nil, err
	}
	return purser.New(h, kr)
}
