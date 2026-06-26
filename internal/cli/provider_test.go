package cli_test

// Tests the CLI provider commands using a sqlite database and seeded coffer keys.

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/internal/cli"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	store "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/filter"
)

func TestRunProviderAdd(t *testing.T) {
	t.Run("returns error when coffer disabled", func(t *testing.T) {
		dsn := sqliteDSN(t)
		installCLIConfig(t, dsn, false)

		err := RunProviderAdd(context.Background(), ProviderAddOptions{
			DSN:    dsn,
			Type:   client.ProviderTypeOpenRouter.String(),
			Name:   "OpenRouter",
			Slug:   "openrouter-no-coffer",
			APIKey: "secret",
		})
		require.ErrorContains(t, err, "coffer is disabled")
	})

	t.Run("creates provider with stored credentials", func(t *testing.T) {
		dsn := sqliteDSN(t)
		conf := installCLIConfig(t, dsn, true)
		seedCofferKeys(t, dsn, conf.Coffer)

		slug := "openrouter-add-success"
		err := RunProviderAdd(context.Background(), ProviderAddOptions{
			DSN:    dsn,
			Type:   client.ProviderTypeOpenRouter.String(),
			Name:   "OpenRouter",
			Slug:   slug,
			APIKey: "secret",
		})
		require.NoError(t, err)

		st := openStore(t, dsn)
		defer st.Close()

		provider := mustProviderBySlug(t, st, slug)
		require.True(t, provider.Credentials.Valid)
		require.NotZero(t, provider.Credentials.ULID)

		_, err = st.RetrieveCofferSecret(context.Background(), coffer.ProviderCredentialsNamespace, provider.Credentials.ULID)
		require.NoError(t, err)
	})
}

func TestRunProviderUpdateCreds(t *testing.T) {
	t.Run("invalid id returns validation error", func(t *testing.T) {
		err := RunProviderUpdateCreds(context.Background(), ProviderUpdateCredsOptions{
			ID:     "not-a-ulid",
			APIKey: "secret",
		})
		require.ErrorContains(t, err, "provider update-creds: invalid --id")
	})

	t.Run("rotates provider credentials secret", func(t *testing.T) {
		dsn := sqliteDSN(t)
		conf := installCLIConfig(t, dsn, true)
		seedCofferKeys(t, dsn, conf.Coffer)

		slug := "openrouter-update-success"
		require.NoError(t, RunProviderAdd(context.Background(), ProviderAddOptions{
			DSN:    dsn,
			Type:   client.ProviderTypeOpenRouter.String(),
			Name:   "OpenRouter",
			Slug:   slug,
			APIKey: "first-secret",
		}))

		st := openStore(t, dsn)
		defer st.Close()

		before := mustProviderBySlug(t, st, slug)
		require.True(t, before.Credentials.Valid)

		require.NoError(t, RunProviderUpdateCreds(context.Background(), ProviderUpdateCredsOptions{
			DSN:    dsn,
			ID:     before.ID.String(),
			APIKey: "rotated-secret",
		}))

		after, err := st.RetrieveProvider(context.Background(), before.ID)
		require.NoError(t, err)
		require.True(t, after.Credentials.Valid)
		require.NotEqual(t, before.Credentials.ULID, after.Credentials.ULID)

		_, err = st.RetrieveCofferSecret(context.Background(), coffer.ProviderCredentialsNamespace, after.Credentials.ULID)
		require.NoError(t, err)
	})
}

// Tests helper functions for provider creation and credential rotation.
func TestProviderHelpers(t *testing.T) {
	t.Run("providerCreateFromOptions applies openrouter defaults", func(t *testing.T) {
		payload, err := ProviderCreateFromOptionsForTest(ProviderAddOptions{
			Type:   client.ProviderTypeOpenRouter.String(),
			Name:   "OpenRouter",
			APIKey: "secret",
		})
		require.NoError(t, err)
		require.NotNil(t, payload)
		require.NotNil(t, payload.Credentials)

		require.Equal(t, "https://openrouter.ai/api/v1", payload.Endpoint)
		require.Equal(t, "https://openrouter.ai/api/v1/models", payload.CatalogURL)
		require.Equal(t, client.APITypeOpenAIChatCompletions, payload.APIType)
		require.Equal(t, client.AuthTypeAPIKey, payload.AuthType)
		require.Equal(t, client.AuthTypeAPIKey, payload.Credentials.Type)
		require.Equal(t, "secret", payload.Credentials.APIKey)
	})

	t.Run("credentialsFromOptions infers api key auth and trims", func(t *testing.T) {
		creds, err := CredentialsFromOptionsForTest("", "  secret  ")
		require.NoError(t, err)
		require.NotNil(t, creds)
		require.Equal(t, client.AuthTypeAPIKey, creds.Type)
		require.Equal(t, "secret", creds.APIKey)
	})
}

//=============================================================================
// Helper Functions
//=============================================================================

func sqliteDSN(t *testing.T) string {
	t.Helper()
	return "sqlite3:///" + filepath.ToSlash(filepath.Join(t.TempDir(), "store.db"))
}

func installCLIConfig(t *testing.T, dsn string, enableCoffer bool) config.Config {
	t.Helper()

	conf := conftest.Unmarked()
	conf.DatabaseURL = dsn
	if enableCoffer {
		conf.Coffer = config.CofferConfig{
			Enabled: true,
			Keys: map[string]config.CofferKey{
				coffer.DefaultNamespace: config.CofferKey(conftest.TestCofferDefaultPEM),
			},
		}
	}

	require.NoError(t, config.Set(conf))
	t.Cleanup(config.Reset)
	return conf
}

func seedCofferKeys(t *testing.T, dsn string, cfg config.CofferConfig) {
	t.Helper()

	st := openStore(t, dsn)
	defer st.Close()

	for ns, key := range cfg.Keys {
		lck, err := key.Locker()
		require.NoError(t, err)

		row, err := coffer.NewCofferKeyRow(ns, lck)
		require.NoError(t, err)
		require.NoError(t, st.CreateCofferKey(context.Background(), row))
	}
}

func openStore(t *testing.T, dsn string) *store.Store {
	t.Helper()
	st, err := store.Open(dsn)
	require.NoError(t, err)
	return st
}

func mustProviderBySlug(t *testing.T, st *store.Store, slug string) *models.Provider {
	t.Helper()

	rows, err := st.ListProviders(context.Background(), (&filter.Filter{}).Where("slug", filter.Eq, slug))
	require.NoError(t, err)
	require.Len(t, rows, 1)
	return rows[0]
}
