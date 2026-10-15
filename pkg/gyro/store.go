package gyro

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/horizon/errors"
	"go.rtnl.ai/horizon/provider"
)

// One step method to retrive the default provider and its credentials in a single
// transaction. This method is used when a task has no provider set.
//
// TODO: we need to filter by model - e.g. find the default provider that supports the
// model specified in the task.
func (g *Gyro) RetrieveDefaultProviderConfig(ctx context.Context) (conf *provider.Config, err error) {
	err = g.db.WithReadOnly(ctx, func(tx *store.Txn) (terr error) {
		// TODO: Retrieve the provider credentials to include in the config

		return nil
	})
	return conf, err
}

// ResolveProvider is used when the task has a provider set. If the provider is missing
// information or credentials, it will be retrieved from the database. The most common
// use case is to set only the provider ID on the task and let the gyro package resolve
// the provider configuration and credentials from the database.
func (g *Gyro) ResolveProvider(ctx context.Context, conf *provider.Config) (err error) {
	// Check if the provider configuration is ready for gyro.
	if err = conf.Validate(); err == nil {
		// The provider configuration is ready for gyro.
		return nil
	}

	// An ID is required to resolve the provider (otherwise default provider should be used).
	if conf.ID.IsZero() {
		return errors.New("invalid provider ID")
	}

	// The provider configuration is not ready for gyro. Retrieve the provider from the database.
	err = g.db.WithReadOnly(ctx, func(tx *store.Txn) (terr error) {
		// TODO: Retrieve the provider credentials

		return nil
	})

	return err

}
