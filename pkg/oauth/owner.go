package oauth

import (
	"go.rtnl.ai/endeavor/pkg/store/oauth/types"
	"go.rtnl.ai/ulid"
)

//=============================================================================
// Types
//=============================================================================

// OwnerKind identifies the Endeavor entity that owns an OAuth grant.
type OwnerKind = types.OwnerKind

const (
	OwnerKindUnknown     = types.OwnerKindUnknown
	OwnerKindIntegration = types.OwnerKindIntegration
	OwnerKindUser        = types.OwnerKindUser
)

// Owner identifies the Endeavor object that owns an OAuth grant.
type Owner struct {
	Kind OwnerKind
	ID   ulid.ULID
}
