package cli

// Operator CLI entrypoints for provider bootstrap and credential rotation.

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"

	api "go.rtnl.ai/endeavor/pkg/api/v2"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal/filter"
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
	ImagesURL        string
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

const defaultProviderCredentialName = "default"

// RunProviderAdd creates a provider row and optionally stores credentials in coffer.
func RunProviderAdd(ctx context.Context, opts ProviderAddOptions) (err error) {
	payload, creds, err := providerCreateFromOptions(opts)
	if err != nil {
		return err
	}
	if err = payload.Validate(http.MethodPost); err != nil {
		return err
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

	if err = st.CreateProvider(ctx, model); err != nil {
		return err
	}

	fmt.Printf("Provider ID: %s\n", model.ID.String())
	if creds == nil {
		return nil
	}

	credID, err := storeCredentials(ctx, st, conf.Coffer, creds)
	if err != nil {
		return err
	}

	row := &models.ProviderCredential{
		ProviderID: model.ID,
		SecretID:   credID,
		Name:       defaultProviderCredentialName,
		AuthType:   creds.Type(),
		// Promote to default after create to satisfy unique-default constraint.
		IsDefault: false,
	}
	if err = st.CreateProviderCredential(ctx, row); err != nil {
		if derr := credentials.DeleteUnlessFK(ctx, coffer.ProviderCredentialsNamespace, credID); derr != nil {
			return fmt.Errorf("create provider credential: %w (cleanup: %v)", err, derr)
		}
		return err
	}
	if err = st.SetDefaultProviderCredential(ctx, model.ID, credID); err != nil {
		if derr := credentials.DeleteUnlessFK(ctx, coffer.ProviderCredentialsNamespace, credID); derr != nil {
			return fmt.Errorf("set default provider credential: %w (cleanup: %v)", err, derr)
		}
		return err
	}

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

	currentDefault, hasDefault, err := resolveDefaultProviderCredentialForUpdate(ctx, st, id)
	if err != nil {
		return err
	}

	newCredID, err := storeCredentials(ctx, st, conf.Coffer, creds)
	if err != nil {
		return err
	}

	if err = st.WithTx(ctx, nil, func(tx *store.Txn) error {
		next := &models.ProviderCredential{
			ProviderID: id,
			SecretID:   newCredID,
			Name:       defaultProviderCredentialName,
			AuthType:   creds.Type(),
			// Promote after delete/set-default to satisfy unique-default constraint.
			IsDefault: false,
		}

		if hasDefault {
			next.Name = currentDefault.Name
			next.LastUsed = currentDefault.LastUsed
			next.Created = currentDefault.Created
			next.Modified = currentDefault.Modified
		}

		if _, err = tx.CreateProviderCredential(next); err != nil {
			return err
		}

		if hasDefault {
			if _, err = tx.DeleteProviderCredential(id, currentDefault.SecretID); err != nil {
				return err
			}
		}
		return tx.SetDefaultProviderCredential(id, newCredID)
	}); err != nil {
		if derr := credentials.DeleteUnlessFK(ctx, coffer.ProviderCredentialsNamespace, newCredID); derr != nil {
			return fmt.Errorf("rotate provider credentials: %w (cleanup: %v)", err, derr)
		}
		return err
	}

	fmt.Printf("New Credentials ID: %s\n", newCredID.String())

	if hasDefault && err == nil {
		if err = credentials.DeleteUnlessFK(ctx, coffer.ProviderCredentialsNamespace, currentDefault.SecretID); err != nil {
			return err
		}
	}

	return nil
}

// providerCreateFromOptions builds a provider create payload from flags or JSON file.
func providerCreateFromOptions(opts ProviderAddOptions) (*api.Provider, *credentials.Credentials, error) {
	if strings.TrimSpace(opts.OpenRouterAPIKey) != "" { // ignore all other options with '--openrouter <api-key>'
		defaults := api.DefaultProviderOptions(types.ProviderTypeOpenRouter)
		return defaults.APIModel(),
			credentials.APIKey(strings.TrimSpace(opts.OpenRouterAPIKey)),
			nil
	}

	if path := strings.TrimSpace(opts.JSONFile); path != "" { // ignore all other options with '--jsonfile <path>'
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, nil, err
		}

		payload := &api.Provider{}
		if err = json.Unmarshal(data, payload); err != nil {
			return nil, nil, err
		}
		return payload, nil, nil
	}

	if strings.TrimSpace(opts.Type) == "" {
		return nil, nil, fmt.Errorf("provider add requires --type or --jsonfile")
	}

	if strings.TrimSpace(opts.Name) == "" {
		return nil, nil, fmt.Errorf("provider add requires --name or --jsonfile")
	}

	providerType, err := types.ParseProviderType(strings.TrimSpace(opts.Type))
	if err != nil {
		return nil, nil, err
	}

	endpoint := strings.TrimSpace(opts.Endpoint)
	catalogURL := strings.TrimSpace(opts.CatalogURL)
	imagesURL := strings.TrimSpace(opts.ImagesURL)
	apiTypeRaw := strings.TrimSpace(opts.APIType)
	endpoint, catalogURL, imagesURL, apiTypeRaw = applyProviderTypeDefaults(
		providerType, endpoint, catalogURL, imagesURL, apiTypeRaw,
	)
	if endpoint == "" || catalogURL == "" || imagesURL == "" {
		return nil, nil, fmt.Errorf("provider add requires --endpoint, --catalog-url, and --images-url")
	}

	apiType, err := types.ParseAPIType(apiTypeRaw)
	if err != nil {
		return nil, nil, err
	}

	var creds *credentials.Credentials
	if strings.TrimSpace(opts.APIKey) != "" {
		creds, err = credentialsFromOptions("", opts.APIKey)
		if err != nil {
			return nil, nil, fmt.Errorf("provider add: %w", err)
		}
	}

	return &api.Provider{
		Name:         strings.TrimSpace(opts.Name),
		Slug:         strings.TrimSpace(opts.Slug),
		Link:         strings.TrimSpace(opts.Link),
		Description:  strings.TrimSpace(opts.Description),
		ProviderType: providerType,
		Endpoint:     endpoint,
		APIType:      apiType,
		CatalogURL:   catalogURL,
		ImagesURL:    imagesURL,
	}, creds, nil
}

// credentialsFromOptions builds credentials from JSON file or direct flags.
func credentialsFromOptions(jsonPath, apiKey string) (*credentials.Credentials, error) {
	if path := strings.TrimSpace(jsonPath); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}

		creds := &credentials.Credentials{}
		if err = json.Unmarshal(data, creds); err != nil {
			return nil, err
		}
		return creds, nil
	}

	authType, err := inferAuthTypeFromCredentialFlags(apiKey)
	if err != nil {
		return nil, err
	}

	switch authType {
	case auth.TypeAPIKey:
		return credentials.APIKey(strings.TrimSpace(apiKey)), nil
	default:
		return nil, fmt.Errorf("provider update-creds only supports api_key flags; use --jsonfile for other auth types")
	}
}

// inferAuthTypeFromCredentialFlags maps provided credential flags to auth type.
func inferAuthTypeFromCredentialFlags(apiKey string) (auth.Type, error) {
	if strings.TrimSpace(apiKey) != "" {
		return auth.TypeAPIKey, nil
	}

	return auth.TypeUnknown, fmt.Errorf(
		"unable to infer credential auth type from flags; provide --api-key or use --jsonfile",
	)
}

// storeCredentials stores credentials as a new coffer JSON secret.
func storeCredentials(ctx context.Context, st *store.Store, cfg config.CofferConfig, creds *credentials.Credentials) (ulid.ULID, error) {
	if creds == nil {
		return ulid.Zero, fmt.Errorf("credentials are required")
	}
	if !cfg.Enabled {
		return ulid.Zero, fmt.Errorf("coffer is disabled")
	}
	if err := coffer.Init(ctx, st, cfg); err != nil {
		return ulid.Zero, err
	}
	return credentials.Store(ctx, coffer.ProviderCredentialsNamespace, creds)
}

// applyProviderTypeDefaults applies provider-specific and global defaults.
func applyProviderTypeDefaults(
	providerType types.ProviderType,
	endpoint, catalogURL, imagesURL, apiTypeRaw string,
) (string, string, string, string) {
	if defaults := api.DefaultProviderOptions(providerType); defaults != nil {
		if endpoint == "" {
			endpoint = defaults.Endpoint
		}
		if catalogURL == "" {
			catalogURL = defaults.CatalogURL
		}
		if imagesURL == "" {
			imagesURL = defaults.ImagesURL
		}
		if apiTypeRaw == "" && len(defaults.APITypes) > 0 && defaults.APITypes[0] != types.APITypeUnknown {
			apiTypeRaw = defaults.APITypes[0].String()
		}
	}

	// Fallback defaults that currently apply to all provider types.
	if apiTypeRaw == "" {
		apiTypeRaw = types.APITypeOpenAIChatCompletions.String()
	}

	return endpoint, catalogURL, imagesURL, apiTypeRaw
}

// resolveDefaultProviderCredentialForUpdate checks if a single default credential exists.
func resolveDefaultProviderCredentialForUpdate(ctx context.Context, st *store.Store, providerID ulid.ULID) (*models.ProviderCredential, bool, error) {
	if _, err := st.RetrieveProvider(ctx, providerID); err != nil {
		return nil, false, err
	}

	rows, err := st.ListProviderCredentials(ctx, filter.Where("provider_id", filter.Eq, providerID))
	if err != nil {
		return nil, false, err
	}

	var defaults []*models.ProviderCredential
	for _, row := range rows {
		if row.IsDefault {
			defaults = append(defaults, row)
		}
	}

	if len(defaults) == 1 {
		return defaults[0], true, nil
	}
	if len(defaults) > 1 {
		return nil, false, fmt.Errorf("provider update-creds: provider has multiple default credentials; update manually")
	}

	return nil, false, nil
}
