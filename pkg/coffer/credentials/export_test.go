package credentials

import (
	"go.rtnl.ai/endeavor/pkg/coffer/credentials/internal"
	"go.rtnl.ai/endeavor/pkg/horizon/client/auth"
)

// NewForTest constructs credentials with an explicit auth type (tests only).
func NewForTest(typ auth.Type) *Credentials {
	return &Credentials{wire: internal.CredentialsWire{Type: typ}}
}
