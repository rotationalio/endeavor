package credentials

import "go.rtnl.ai/endeavor/pkg/horizon/client/auth"

// NewForTest constructs credentials with an explicit auth type (tests only).
func NewForTest(typ auth.AuthType) *Credentials {
	return &Credentials{typ: typ}
}
