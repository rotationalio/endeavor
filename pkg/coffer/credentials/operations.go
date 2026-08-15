package credentials

import (
	"context"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/purser"
	jsonpurser "go.rtnl.ai/x/purser/wrappers/json"
)

var purserGetFn func() (*purser.Purser, bool)
var jsonPurserGetFn func() (*jsonpurser.Purser, bool)

// SetPurser registers the existing process-default Coffer purser for
// unstructured secret operations. The parent coffer package supplies its
// Default accessor; this package does not create another purser singleton.
func SetPurser(fn func() (*purser.Purser, bool)) {
	purserGetFn = fn
}

// SetJSONPurser registers the process-default coffer JSON purser used by
// [Store], [DeleteUnlessFK], and [Replace]. [go.rtnl.ai/endeavor/pkg/coffer]
// calls this from [coffer.Init].
func SetJSONPurser(fn func() (*jsonpurser.Purser, bool)) {
	jsonPurserGetFn = fn
}

func getPurser() (*purser.Purser, error) {
	if purserGetFn == nil {
		return nil, fmt.Errorf("coffer is not initialized")
	}
	p, ok := purserGetFn()
	if !ok {
		return nil, fmt.Errorf("coffer is not initialized")
	}
	return p, nil
}

func getJSONPurser() (*jsonpurser.Purser, error) {
	if jsonPurserGetFn == nil {
		return nil, fmt.Errorf("coffer is not initialized")
	}
	p, ok := jsonPurserGetFn()
	if !ok {
		return nil, fmt.Errorf("coffer is not initialized")
	}
	return p, nil
}

// Store stores credentials as a new coffer JSON secret in namespace.
func Store(ctx context.Context, namespace string, creds *Credentials) (ulid.ULID, error) {
	if creds == nil {
		return ulid.Zero, fmt.Errorf("credentials are required")
	}

	p, err := getJSONPurser()
	if err != nil {
		return ulid.Zero, err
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

// Load loads credentials from a coffer JSON secret in namespace.
func Load(ctx context.Context, namespace string, id ulid.ULID) (*Credentials, error) {
	p, err := getJSONPurser()
	if err != nil {
		return nil, err
	}
	creds := &Credentials{}
	if err = p.Retrieve(ctx, namespace, id.String(), creds); err != nil {
		return nil, err
	}
	return creds, nil
}

// Update replaces credentials in an existing Coffer JSON secret.
func Update(ctx context.Context, namespace string, id ulid.ULID, creds *Credentials) error {
	if creds == nil {
		return fmt.Errorf("credentials are required")
	}
	p, err := getJSONPurser()
	if err != nil {
		return err
	}
	return p.Update(ctx, namespace, id.String(), creds)
}

// DeleteUnlessFK deletes credentials ignoring FK constraint errors.
func DeleteUnlessFK(ctx context.Context, namespace string, id ulid.ULID) error {
	p, err := getJSONPurser()
	if err != nil {
		return err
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

// Replace stores replacement credentials and then deletes old credentials if
// they are not referenced by any other rows. If deleting the old credentials
// fails, the replacement credentials are still stored and both the new ID and
// the error are returned.
func Replace(ctx context.Context, namespace string, oldID ulid.ULID, creds *Credentials) (newID ulid.ULID, err error) {
	if newID, err = Store(ctx, namespace, creds); err != nil {
		return ulid.Zero, err
	}
	if err = DeleteUnlessFK(ctx, namespace, oldID); err != nil {
		return newID, err
	}
	return newID, nil
}
