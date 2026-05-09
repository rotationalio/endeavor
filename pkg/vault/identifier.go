package vault

// ULID implementation of [go.rtnl.ai/x/vault.Identifier] for vault secret string ids.

import (
	"fmt"

	"go.rtnl.ai/ulid"
)

// ULIDIdentifier implements [go.rtnl.ai/x/vault.Identifier] using go.rtnl.ai/ulid.
type ULIDIdentifier struct{}

// New mints a cryptographically secure ULID string.
func (ULIDIdentifier) New() (string, error) {
	return ulid.MakeSecure().String(), nil
}

// Parse validates id as a ULID.
func (ULIDIdentifier) Parse(id string) error {
	_, err := ulid.Parse(id)
	return err
}

// IDFromBytes encodes 16 raw ULID octets as canonical string form.
func (ULIDIdentifier) IDFromBytes(src []byte) (string, error) {
	if len(src) != 16 {
		return "", fmt.Errorf("vault: ulid raw id must be 16 bytes")
	}
	return ulid.ULID(src).String(), nil
}

// BytesFromID parses the ULID string to 16 raw octets.
func (ULIDIdentifier) BytesFromID(id string) ([]byte, error) {
	u, err := ulid.Parse(id)
	if err != nil {
		return nil, err
	}
	return u.Bytes(), nil
}
