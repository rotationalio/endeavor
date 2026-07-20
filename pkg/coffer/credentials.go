package coffer

// Helper functions for storing and deleting [client.Credentials] in coffer.

import (
	"context"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client"
	"go.rtnl.ai/ulid"
)

// StoreCredentials stores credentials as a new coffer JSON secret in namespace.
// You can use coffer.Namespace* constants for the namespace.
func StoreCredentials(ctx context.Context, namespace string, creds *client.Credentials) (ulid.ULID, error) {
	if creds == nil {
		return ulid.Zero, fmt.Errorf("credentials are required")
	}

	p, ok := DefaultJSON()
	if !ok {
		return ulid.Zero, fmt.Errorf("coffer is not initialized")
	}

	id, err := p.Store(ctx, namespace, creds)
	if err != nil {
		return ulid.Zero, err
	}

	uid, err := ulid.Parse(id)
	if err != nil {
		return ulid.Zero, fmt.Errorf("invalid coffer secret id %q: %w", id, err)
	}

	return uid, nil
}

// DeleteCredentialsUnlessFK deletes credentials ignoring FK constraint errors.
// You can use coffer.Namespace* constants for the namespace.
func DeleteCredentialsUnlessFK(ctx context.Context, namespace string, id ulid.ULID) (err error) {
	p, ok := DefaultJSON()
	if !ok {
		return fmt.Errorf("coffer is not initialized")
	}
	if err = p.Delete(ctx, namespace, id.String()); err != nil {
		if errors.Is(err, errors.ErrDeleteRestricted) ||
			errors.Is(err, errors.TidalErrDeleteRestricted) ||
			errors.Is(err, errors.ErrConstraint) {
			return nil
		}
		return err
	}
	return nil
}

// ReplaceCredentials stores replacement credentials and then deletes old
// credentials if they are not referenced by any other rows. If the deleting
// the old credentials fails, the replacement credentials are still stored and
// both the new ID and the error are returned. You can use coffer.Namespace*
// constants for the namespace.client.
func ReplaceCredentials(ctx context.Context, namespace string, oldID ulid.ULID, creds *client.Credentials) (newID ulid.ULID, err error) {
	if newID, err = StoreCredentials(ctx, namespace, creds); err != nil {
		return ulid.Zero, err
	}
	if err = DeleteCredentialsUnlessFK(ctx, namespace, oldID); err != nil {
		return newID, err
	}
	return newID, nil
}

// RetrieveCredentials retrieves credentials from coffer. You can use
// coffer.Namespace* constants for the namespace.
func RetrieveCredentials(ctx context.Context, namespace string, id ulid.ULID) (creds *client.Credentials, err error) {
	p, ok := DefaultJSON()
	if !ok {
		return nil, fmt.Errorf("coffer is not initialized")
	}

	if err = p.Retrieve(ctx, namespace, id.String(), creds); err != nil {
		return nil, err
	}
	return creds, nil
}
