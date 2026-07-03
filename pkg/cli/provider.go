package cli

// Operator CLI entrypoints for provider bootstrap and credential rotation.

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	store "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/ulid"
)

// ProviderAddOptions carries provider add CLI flags.
type ProviderAddOptions struct {
	DSN              string
	JSONFile         string
	Type             string
	Name             string
	Slug             string
	Link             string
	Description      string
	Endpoint         string
	CatalogURL       string
	APIType          string
	APIKey           string
	OpenRouterAPIKey string // ignores other options if provided
}

// ProviderUpdateCredsOptions carries provider update-creds CLI flags.
type ProviderUpdateCredsOptions struct {
	DSN      string
	ID       string
	JSONFile string
	APIKey   string
}

// RunProviderAdd creates a provider row and stores credentials in coffer.
func RunProviderAdd(ctx context.Context, opts ProviderAddOptions) (err error) {
	payload, err := providerCreateFromOptions(opts)
	if err != nil {
		return err
	}
	if err = payload.Validate(true); err != nil {
		return err
	}
	if payload.Credentials == nil {
		return fmt.Errorf("provider add requires credentials")
	}

	conf, err := config.Get()
	if err != nil {
		return err
	}

	dsn, err := conf.ResolveDatabaseDSN(opts.DSN)
	if err != nil {
		return fmt.Errorf("provider add: %w", err)
	}

	st, err := store.Open(dsn)
	if err != nil {
		return err
	}
	defer st.Close()

	model, err := payload.Model()
	if err != nil {
		return err
	}

	credID, err := storeCredentials(ctx, st, conf.Coffer, payload.Credentials)
	if err != nil {
		return err
	}
	model.Credentials = ulid.NullULID{ULID: credID, Valid: true}

	if err = st.CreateProvider(ctx, model); err != nil {
		return err
	}

	fmt.Printf("Provider ID: %s\n", model.ID.String())
	fmt.Printf("Credentials ID: %s\n", credID.String())

	return nil
}

// RunProviderUpdateCreds rotates credentials for a provider row.
func RunProviderUpdateCreds(ctx context.Context, opts ProviderUpdateCredsOptions) (err error) {
	id, err := ulid.Parse(strings.TrimSpace(opts.ID))
	if err != nil {
		return fmt.Errorf("provider update-creds: invalid --id: %w", err)
	}

	creds, err := credentialsFromOptions(opts.JSONFile, opts.APIKey)
	if err != nil {
		return err
	}
	if err = creds.ValidateFor("credentials"); err != nil {
		return err
	}

	conf, err := config.Get()
	if err != nil {
		return err
	}

	dsn, err := conf.ResolveDatabaseDSN(opts.DSN)
	if err != nil {
		return fmt.Errorf("provider update-creds: %w", err)
	}

	st, err := store.Open(dsn)
	if err != nil {
		return err
	}
	defer st.Close()

	provider, err := st.RetrieveProvider(ctx, id)
	if err != nil {
		return err
	}
	oldCredID := provider.Credentials

	credID, err := storeCredentials(ctx, st, conf.Coffer, creds)
	if err != nil {
		return err
	}
	provider.Credentials = ulid.NullULID{ULID: credID, Valid: true}
	if err = st.UpdateProvider(ctx, provider); err != nil {
		return err
	}

	fmt.Printf("New Credentials ID: %s\n", credID.String())

	if oldCredID.Valid && oldCredID.ULID != credID {
		if err = coffer.DeleteCredentialsUnlessFK(ctx, coffer.ProviderCredentialsNamespace, oldCredID.ULID); err != nil {
			return err
		}
	}

	return nil
}

// providerCreateFromOptions builds a provider create payload from flags or JSON file.
func providerCreateFromOptions(opts ProviderAddOptions) (*api.ProviderCreate, error) {
	if strings.TrimSpace(opts.OpenRouterAPIKey) != "" { // ignore all other options with '--openrouter <api-key>'
		return &api.ProviderCreate{
			Provider:    *(api.DefaultProvider(client.ProviderTypeOpenRouter)),
			Credentials: &client.Credentials{Type: client.AuthTypeAPIKey, APIKey: strings.TrimSpace(opts.OpenRouterAPIKey)},
		}, nil
	}

	if path := strings.TrimSpace(opts.JSONFile); path != "" { // ignore all other options with '--jsonfile <path>'
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}

		payload := &api.ProviderCreate{}
		if err = json.Unmarshal(data, payload); err != nil {
			return nil, err
		}
		return payload, nil
	}

	if strings.TrimSpace(opts.Type) == "" {
		return nil, fmt.Errorf("provider add requires --type or --jsonfile")
	}

	if strings.TrimSpace(opts.Name) == "" {
		return nil, fmt.Errorf("provider add requires --name or --jsonfile")
	}

	providerType, err := client.ParseProviderType(strings.TrimSpace(opts.Type))
	if err != nil {
		return nil, err
	}

	endpoint := strings.TrimSpace(opts.Endpoint)
	catalogURL := strings.TrimSpace(opts.CatalogURL)
	apiTypeRaw := strings.TrimSpace(opts.APIType)
	endpoint, catalogURL, apiTypeRaw = applyProviderTypeDefaults(
		providerType, endpoint, catalogURL, apiTypeRaw,
	)
	if endpoint == "" || catalogURL == "" {
		return nil, fmt.Errorf("provider add requires --endpoint and --catalog-url")
	}

	apiType, err := client.ParseAPIType(apiTypeRaw)
	if err != nil {
		return nil, err
	}
	authType, err := inferAuthTypeFromCredentialFlags(opts.APIKey)
	if err != nil {
		return nil, err
	}

	creds := &client.Credentials{Type: authType}
	switch authType {
	case client.AuthTypeAPIKey:
		creds.APIKey = strings.TrimSpace(opts.APIKey)
	default:
		return nil, fmt.Errorf("provider add only supports api_key flags; use --jsonfile for other auth types")
	}

	return &api.ProviderCreate{
		Provider: api.Provider{
			Name:         strings.TrimSpace(opts.Name),
			Slug:         strings.TrimSpace(opts.Slug),
			Link:         strings.TrimSpace(opts.Link),
			Description:  strings.TrimSpace(opts.Description),
			ProviderType: providerType,
			Endpoint:     endpoint,
			APIType:      apiType,
			CatalogURL:   catalogURL,
			AuthType:     authType,
		},
		Credentials: creds,
	}, nil
}

// credentialsFromOptions builds credentials from JSON file or direct flags.
func credentialsFromOptions(jsonPath, apiKey string) (*client.Credentials, error) {
	if path := strings.TrimSpace(jsonPath); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}

		creds := &client.Credentials{}
		if err = json.Unmarshal(data, creds); err != nil {
			return nil, err
		}
		return creds, nil
	}

	authType, err := inferAuthTypeFromCredentialFlags(apiKey)
	if err != nil {
		return nil, err
	}

	creds := &client.Credentials{Type: authType}
	switch authType {
	case client.AuthTypeAPIKey:
		creds.APIKey = strings.TrimSpace(apiKey)
	default:
		return nil, fmt.Errorf("provider update-creds only supports api_key flags; use --jsonfile for other auth types")
	}

	return creds, nil
}

// inferAuthTypeFromCredentialFlags maps provided credential flags to auth type.
func inferAuthTypeFromCredentialFlags(apiKey string) (client.AuthType, error) {
	if strings.TrimSpace(apiKey) != "" {
		return client.AuthTypeAPIKey, nil
	}

	return client.AuthTypeUnknown, fmt.Errorf(
		"unable to infer credential auth type from flags; provide --api-key or use --jsonfile",
	)
}

// storeCredentials stores credentials as a new coffer JSON secret.
func storeCredentials(ctx context.Context, st *store.Store, cfg config.CofferConfig, creds *client.Credentials) (ulid.ULID, error) {
	if creds == nil {
		return ulid.Zero, fmt.Errorf("credentials are required")
	}
	if !cfg.Enabled {
		return ulid.Zero, fmt.Errorf("coffer is disabled")
	}
	if err := coffer.Init(ctx, st, cfg); err != nil {
		return ulid.Zero, err
	}
	return coffer.StoreCredentials(ctx, coffer.ProviderCredentialsNamespace, creds)
}

// applyProviderTypeDefaults applies provider-specific and global defaults.
func applyProviderTypeDefaults(
	providerType client.ProviderType,
	endpoint, catalogURL, apiTypeRaw string,
) (string, string, string) {
	switch providerType {
	case client.ProviderTypeOpenRouter:
		if endpoint == "" {
			endpoint = "https://openrouter.ai/api/v1"
		}
		if catalogURL == "" {
			catalogURL = "https://openrouter.ai/api/v1/models"
		}
	}

	// Fallback defaults that currently apply to all provider types.
	if apiTypeRaw == "" {
		apiTypeRaw = client.APITypeOpenAIChatCompletions.String()
	}

	return endpoint, catalogURL, apiTypeRaw
}
