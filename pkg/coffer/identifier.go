package coffer

import (
	"fmt"

	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/purser/hold/identifier"
)

// ULIDIdentifier implements [identifier.Identifier] using
// [go.rtnl.ai/ulid].
type ULIDIdentifier struct{}

// ULIDIdentifier implements [identifier.Identifier].
var _ identifier.Identifier = ULIDIdentifier{}

// New mints a cryptographically secure [ulid.ULID] string.
func (ULIDIdentifier) New() (string, error) {
	return ulid.MakeSecure().String(), nil
}

// Parse validates id as a [ulid.ULID] string.
func (ULIDIdentifier) Parse(id string) error {
	_, err := ulid.Parse(id)
	return err
}

// MarshalBinary encodes the canonical [ulid.ULID] string to 16 raw octets.
func (ULIDIdentifier) MarshalBinary(id string) ([]byte, error) {
	u, err := ulid.Parse(id)
	if err != nil {
		return nil, err
	}
	return append([]byte(nil), u.Bytes()...), nil
}

// UnmarshalBinary decodes 16 raw [ulid.ULID] octets to the canonical string form.
func (ULIDIdentifier) UnmarshalBinary(src []byte) (string, error) {
	if len(src) != 16 {
		return "", fmt.Errorf("coffer: ulid raw id must be 16 bytes")
	}
	return ulid.ULID(src).String(), nil
}
