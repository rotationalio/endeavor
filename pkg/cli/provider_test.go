package cli_test

// Tests the CLI provider commands using a sqlite database and seeded coffer keys.

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	. "go.rtnl.ai/endeavor/pkg/cli"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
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
		rows := mustProviderCredentialsByProviderID(t, st, provider.ID)
		require.Len(t, rows, 1)
		require.Equal(t, "default", rows[0].Name)
		require.Equal(t, client.AuthTypeAPIKey, rows[0].AuthType)
		require.True(t, rows[0].IsDefault)

		_, err = st.RetrieveCofferSecret(context.Background(), coffer.ProviderCredentialsNamespace, rows[0].SecretID)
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
		before := mustProviderBySlug(t, st, slug)
		beforeRows := mustProviderCredentialsByProviderID(t, st, before.ID)
		require.Len(t, beforeRows, 1)
		beforeSecretID := beforeRows[0].SecretID
		require.NoError(t, st.Close())

		require.NoError(t, RunProviderUpdateCreds(context.Background(), ProviderUpdateCredsOptions{
			DSN:    dsn,
			ID:     before.ID.String(),
			APIKey: "rotated-secret",
		}))

		st = openStore(t, dsn)
		defer st.Close()

		afterRows := mustProviderCredentialsByProviderID(t, st, before.ID)
		require.Len(t, afterRows, 1)
		require.NotEqual(t, beforeSecretID, afterRows[0].SecretID)

		_, err := st.RetrieveCofferSecret(context.Background(), coffer.ProviderCredentialsNamespace, afterRows[0].SecretID)
		require.NoError(t, err)
		_, err = st.RetrieveCofferSecret(context.Background(), coffer.ProviderCredentialsNamespace, beforeSecretID)
		require.Error(t, err)
	})

	t.Run("inserts default when none exists", func(t *testing.T) {
		dsn := sqliteDSN(t)
		conf := installCLIConfig(t, dsn, true)
		seedCofferKeys(t, dsn, conf.Coffer)

		slug := "openrouter-update-insert-default"
		require.NoError(t, RunProviderAdd(context.Background(), ProviderAddOptions{
			DSN:    dsn,
			Type:   client.ProviderTypeOpenRouter.String(),
			Name:   "OpenRouter",
			Slug:   slug,
			APIKey: "first-secret",
		}))

		st := openStore(t, dsn)
		provider := mustProviderBySlug(t, st, slug)
		rows := mustProviderCredentialsByProviderID(t, st, provider.ID)
		require.Len(t, rows, 1)

		rows[0].IsDefault = false
		require.NoError(t, st.UpdateProviderCredential(context.Background(), rows[0]))

		originalSecretID := rows[0].SecretID
		require.NoError(t, st.Close())

		require.NoError(t, RunProviderUpdateCreds(context.Background(), ProviderUpdateCredsOptions{
			DSN:    dsn,
			ID:     provider.ID.String(),
			APIKey: "second-secret",
		}))

		st = openStore(t, dsn)
		defer st.Close()

		afterRows := mustProviderCredentialsByProviderID(t, st, provider.ID)
		require.Len(t, afterRows, 2)

		var defaultCount int
		var newDefault *models.ProviderCredential
		for _, row := range afterRows {
			if row.IsDefault {
				defaultCount++
				newDefault = row
			}
		}
		require.Equal(t, 1, defaultCount)
		require.NotNil(t, newDefault)
		require.NotEqual(t, originalSecretID, newDefault.SecretID)
		require.Equal(t, "default", newDefault.Name)

		_, err := st.RetrieveCofferSecret(context.Background(), coffer.ProviderCredentialsNamespace, originalSecretID)
		require.NoError(t, err, "non-default original secret should be preserved")
		_, err = st.RetrieveCofferSecret(context.Background(), coffer.ProviderCredentialsNamespace, newDefault.SecretID)
		require.NoError(t, err)
	})
}

// Tests helper functions for provider creation and credential rotation.
func TestProviderHelpers(t *testing.T) {
	t.Run("providerCreateFromOptions applies openrouter defaults", func(t *testing.T) {
		payload, creds, err := ProviderCreateFromOptionsForTest(ProviderAddOptions{
			Type:   client.ProviderTypeOpenRouter.String(),
			Name:   "OpenRouter",
			APIKey: "secret",
		})
		require.NoError(t, err)
		require.NotNil(t, payload)
		require.NotNil(t, creds)

		require.Equal(t, "https://openrouter.ai/api/v1", payload.Endpoint)
		require.Equal(t, "https://openrouter.ai/api/v1/models", payload.CatalogURL)
		require.Equal(t, client.APITypeOpenAIChatCompletions, payload.APIType)
		require.Equal(t, client.AuthTypeAPIKey, creds.Type)
		require.Equal(t, "secret", creds.APIKey)
	})

	t.Run("providerCreateFromOptions applies openai defaults", func(t *testing.T) {
		payload, creds, err := ProviderCreateFromOptionsForTest(ProviderAddOptions{
			Type:   client.ProviderTypeOpenAI.String(),
			Name:   "OpenAI",
			APIKey: "secret",
		})
		require.NoError(t, err)
		require.NotNil(t, payload)
		require.NotNil(t, creds)

		require.Equal(t, "https://api.openai.com/v1", payload.Endpoint)
		require.Equal(t, "https://api.openai.com/v1/models", payload.CatalogURL)
		require.Equal(t, client.APITypeOpenAIResponses, payload.APIType)
		require.Equal(t, client.AuthTypeAPIKey, creds.Type)
		require.Equal(t, "secret", creds.APIKey)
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
	conf.Coffer = config.CofferConfig{
		Enabled: false,
	}
	if enableCoffer {
		conf.Coffer.Enabled = true
		conf.Coffer.Keys = map[string]config.CofferKey{
			coffer.DefaultNamespace: config.CofferKey(conftest.TestCofferDefaultPEM),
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

func mustProviderCredentialsByProviderID(t *testing.T, st *store.Store, providerID ulid.ULID) []*models.ProviderCredential {
	t.Helper()
	rows, err := st.ListProviderCredentials(context.Background(), (&filter.Filter{}).Where("provider_id", filter.Eq, providerID))
	require.NoError(t, err)
	return rows
}
