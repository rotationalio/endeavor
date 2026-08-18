package gyro

import (
	"context"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/coffer/credentials"
	"go.rtnl.ai/endeavor/pkg/horizon/client/config"
	"go.rtnl.ai/endeavor/pkg/horizon/errors"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

// One step method to retrive the default provider and its credentials in a single
// transaction. This method is used when a task has no provider set.
//
// TODO: we need to filter by model - e.g. find the default provider that supports the
// model specified in the task.
func (g *Gyro) RetrieveDefaultProviderConfig(ctx context.Context) (conf *config.Provider, err error) {
	err = g.db.WithReadOnly(ctx, func(tx *store.Txn) (terr error) {
		var provider *models.Provider
		if provider, terr = tx.RetrieveDefaultProvider(); terr != nil {
			return terr
		}

		conf = &config.Provider{
			ID:                provider.ID,
			APIType:           provider.APIType,
			InferenceEndpoint: provider.Endpoint,
			ProviderType:      provider.ProviderType,
			CatalogEndpoint:   provider.CatalogURL,
			ImagesEndpoint:    provider.ImagesURL,
		}

		var creds *models.ProviderCredential
		if creds, terr = tx.RetrieveDefaultProviderCredential(provider.ID); terr != nil {
			return terr
		}

		if conf.Credentials, terr = credentials.Load(ctx, coffer.ProviderCredentialsNamespace, creds.SecretID); err != nil {
			return terr
		}

		return nil
	})
	return conf, err
}

// ResolveProvider is used when the task has a provider set. If the provider is missing
// information or credentials, it will be retrieved from the database. The most common
// use case is to set only the provider ID on the task and let the gyro package resolve
// the provider configuration and credentials from the database.
func (g *Gyro) ResolveProvider(ctx context.Context, conf *config.Provider) (err error) {
	// Check if the provider configuration is ready for gyro.
	if err = conf.Validate(); err == nil {
		// The provider configuration is ready for gyro.
		return nil
	}

	// An ID is required to resolve the provider (otherwise default provider should be used).
	if conf.ID.IsZero() {
		return errors.ErrInvalidID
	}

	// The provider configuration is not ready for gyro. Retrieve the provider from the database.
	err = g.db.WithReadOnly(ctx, func(tx *store.Txn) (terr error) {
		var provider *models.Provider
		if provider, terr = tx.RetrieveProvider(conf.ID); terr != nil {
			return fmt.Errorf("could not resolve provider %s: %w", conf.ID, terr)
		}

		conf.APIType = provider.APIType
		conf.InferenceEndpoint = provider.Endpoint
		conf.ProviderType = provider.ProviderType
		conf.CatalogEndpoint = provider.CatalogURL
		conf.ImagesEndpoint = provider.ImagesURL

		// TODO: how do we retrieve specific credentials, e.g. for an environment?
		var creds *models.ProviderCredential
		if creds, terr = tx.RetrieveDefaultProviderCredential(provider.ID); terr != nil {
			return fmt.Errorf("could not resolve credentials for provider %s: %w", provider.ID, terr)
		}

		if conf.Credentials, terr = credentials.Load(ctx, coffer.ProviderCredentialsNamespace, creds.SecretID); err != nil {
			return terr
		}

		return nil
	})

	return err

}
