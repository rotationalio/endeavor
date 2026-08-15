package credentials

import (
	"context"
	"fmt"

	"go.rtnl.ai/ulid"
)

// StoreOpaque stores a short-lived opaque value with the existing default
// Coffer purser. Unlike [Store], it does not wrap the value as JSON.
func StoreOpaque(ctx context.Context, namespace, value string) (ulid.ULID, error) {
	if value == "" {
		return ulid.Zero, fmt.Errorf("opaque secret value is required")
	}

	p, err := getPurser()
	if err != nil {
		return ulid.Zero, err
	}

	id, err := p.Store(ctx, namespace, []byte(value))
	if err != nil {
		return ulid.Zero, err
	}
	return ulid.Parse(id)
}

// LoadOpaque loads an opaque Coffer value with the existing default purser.
func LoadOpaque(ctx context.Context, namespace string, id ulid.ULID) (string, error) {
	p, err := getPurser()
	if err != nil {
		return "", err
	}

	var data []byte
	if data, err = p.Retrieve(ctx, namespace, id.String()); err != nil {
		return "", err
	}
	value := string(data)
	if value == "" {
		return "", fmt.Errorf("opaque secret value is empty")
	}
	return value, nil
}
