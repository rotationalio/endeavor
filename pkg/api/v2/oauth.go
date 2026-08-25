package api

import (
	"time"

	"go.rtnl.ai/endeavor/pkg/oauth"
	"go.rtnl.ai/ulid"
)

// OAuthBeginInput is the generic backend input for starting a durable
// authorization flow. It contains no secret material.
type OAuthBeginInput struct {
	Owner OAuthOwner `json:"owner"`
}

// OAuthBeginOutput contains only public browser-flow data.
type OAuthBeginOutput struct {
	FlowID           string `json:"flowId"`
	AuthorizationURL string `json:"authorizationUrl"`
}

// OAuthStatusOutput is the public state of one durable authorization flow.
type OAuthStatusOutput struct {
	FlowID    string           `json:"flowId"`
	Status    oauth.FlowStatus `json:"status"`
	ErrorCode string           `json:"errorCode,omitempty"`
	ExpiresAt time.Time        `json:"expiresAt,omitzero"`
}

// OAuthOwner identifies the server-side owner of a flow without exposing
// credentials or token references.
type OAuthOwner struct {
	Kind oauth.OwnerKind `json:"kind"`
	ID   ulid.ULID       `json:"id"`
}
