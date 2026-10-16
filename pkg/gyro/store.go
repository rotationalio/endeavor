package gyro

import (
	"context"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/horizon/provider"
	"go.rtnl.ai/ulid"
)

// RetrieveDefaultProviderConfig loads the application's default provider and its
// credentials from the same transaction.
func (g *Gyro) RetrieveDefaultProviderConfig(ctx context.Context) (conf *provider.Config, err error) {
	err = g.db.WithReadOnly(ctx, func(tx *store.Txn) error {
		p, err := tx.RetrieveDefaultProvider()
		if err != nil {
			return fmt.Errorf("retrieve default provider: %w", err)
		}

		conf, err = providerConfig(ctx, tx, p, ulid.Zero)
		if err != nil {
			return err
		}

		if err := conf.Validate(); err != nil {
			return fmt.Errorf("invalid default provider %s: %w", p.ID, err)
		}

		return nil
	})

	return conf, err
}

// ResolveProvider accepts complete explicit configurations, or fills missing
// fields from the persisted provider and its current default credential.
func (g *Gyro) ResolveProvider(ctx context.Context, conf *provider.Config) error {
	if err := conf.Validate(); err == nil {
		return nil
	}

	if conf == nil || conf.ID.IsZero() {
		return fmt.Errorf("resolve provider: provider ID is required")
	}

	return g.db.WithReadOnly(ctx, func(tx *store.Txn) error {
		p, err := tx.RetrieveProvider(conf.ID)
		if err != nil {
			return fmt.Errorf("could not resolve provider %s: %w", conf.ID, err)
		}

		resolved, err := providerConfig(ctx, tx, p, ulid.Zero)
		if err != nil {
			return err
		}

		if conf.APIType != provider.APITypeUnknown {
			resolved.APIType = conf.APIType
		}

		if conf.ProviderType != provider.ProviderTypeUnknown {
			resolved.ProviderType = conf.ProviderType
		}

		if conf.InferenceEndpoint != "" {
			resolved.InferenceEndpoint = conf.InferenceEndpoint
		}

		if conf.CatalogEndpoint != "" {
			resolved.CatalogEndpoint = conf.CatalogEndpoint
		}

		if conf.DefaultModel != "" {
			resolved.DefaultModel = conf.DefaultModel
		}

		if conf.Credentials != nil {
			resolved.Credentials = conf.Credentials
		}

		if err := resolved.Validate(); err != nil {
			return fmt.Errorf("invalid provider %s: %w", conf.ID, err)
		}

		*conf = *resolved
		return nil
	})
}

// resolveExperimentProvider applies model-specific settings to the associated
// provider, never substituting the global default when that provider is missing.
func (g *Gyro) resolveExperimentProvider(ctx context.Context, modelID ulid.ULID) (conf *provider.Config, err error) {
	err = g.db.WithReadOnly(ctx, func(tx *store.Txn) error {
		model, err := tx.RetrieveModel(modelID)
		if err != nil {
			return fmt.Errorf("retrieve experiment model %s: %w", modelID, err)
		}

		var p *models.Provider
		if model.ProviderID.Valid {
			p, err = tx.RetrieveProvider(model.ProviderID.ULID)
		} else {
			p, err = tx.RetrieveDefaultProvider()
		}
		if err != nil {
			return fmt.Errorf("resolve experiment model provider: %w", err)
		}

		credentialID := ulid.Zero
		if model.Credentials.Valid {
			credentialID = model.Credentials.ULID
		}

		if conf, err = providerConfig(ctx, tx, p, credentialID); err != nil {
			return err
		}

		if model.APIType != provider.APITypeUnknown {
			conf.APIType = model.APIType
		}

		if model.Endpoint.Valid {
			conf.InferenceEndpoint = model.Endpoint.String
		}

		if model.Credentials.Valid && conf.Credentials.Type() != model.AuthType {
			return fmt.Errorf("model %s credential type does not match stored metadata", modelID)
		}

		if err := conf.Validate(); err != nil {
			return fmt.Errorf("invalid provider %s for model %s: %w", conf.ID, modelID, err)
		}

		return nil
	})

	return conf, err
}

// providerConfig builds a Horizon configuration from a stored provider and loads
// its credentials through the same transaction's Coffer store. A zero credentialID
// selects the provider's default credential; a nonzero ID selects that provider's
// matching credential. It fills the default API type, reads extra.default_model,
// and checks the credential type against its metadata. Callers validate the final
// configuration after applying any explicit or model-specific overrides.
func providerConfig(ctx context.Context, tx *store.Txn, p *models.Provider, credentialID ulid.ULID) (*provider.Config, error) {
	conf := &provider.Config{
		ID:                p.ID,
		ProviderType:      p.ProviderType,
		APIType:           p.APIType,
		InferenceEndpoint: p.Endpoint,
		CatalogEndpoint:   p.CatalogURL,
	}

	if conf.APIType == provider.APITypeUnknown {
		conf.APIType = p.ProviderType.SupportedAPITypes()[0]
	}

	// OpenAI-compatible providers require an explicit default model. Keep this
	// setting in the existing provider extra object rather than guessing a model.
	if p.Extra.Valid {
		var extra struct {
			DefaultModel string `json:"default_model"`
		}

		if err := p.Extra.UnmarshalTo(&extra); err != nil {
			return nil, fmt.Errorf("decode provider %s settings: %w", p.ID, err)
		}

		conf.DefaultModel = extra.DefaultModel
	}

	var (
		metadata *models.ProviderCredential
		err      error
	)

	if credentialID.IsZero() {
		metadata, err = tx.RetrieveDefaultProviderCredential(p.ID)
	} else {
		metadata, err = tx.RetrieveProviderCredential(p.ID, credentialID)
	}
	if err != nil {
		return nil, fmt.Errorf("retrieve provider %s credential: %w", p.ID, err)
	}

	secrets, err := credentials.NewTransaction(tx.Tx)
	if err != nil {
		return nil, fmt.Errorf("load provider %s credential: %w", p.ID, err)
	}

	if conf.Credentials, err = secrets.Load(ctx, coffer.ProviderCredentialsNamespace, metadata.SecretID); err != nil {
		return nil, fmt.Errorf("load provider %s credential: %w", p.ID, err)
	}

	if conf.Credentials.Type() != metadata.AuthType {
		return nil, fmt.Errorf("provider %s credential type does not match stored metadata", p.ID)
	}

	return conf, nil
}
