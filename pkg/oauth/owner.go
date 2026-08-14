package oauth

import storeoauth "go.rtnl.ai/endeavor/pkg/store/oauth"

//=============================================================================
// Types
//=============================================================================

// OwnerKind identifies the Endeavor entity that owns an OAuth grant.
type OwnerKind = storeoauth.OwnerKind

const (
	OwnerKindUnknown     = storeoauth.OwnerKindUnknown
	OwnerKindIntegration = storeoauth.OwnerKindIntegration
	OwnerKindUser        = storeoauth.OwnerKindUser
)

// Owner identifies the Endeavor object that owns an OAuth grant.
type Owner struct {
	Kind OwnerKind
	ID   string
}
