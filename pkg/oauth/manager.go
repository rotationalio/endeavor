package oauth

import (
	"net/http"

	"go.opentelemetry.io/otel"
	oauthhttp "go.rtnl.ai/endeavor/pkg/oauth/http"
	store "go.rtnl.ai/endeavor/pkg/store/oauth"
)

var tracer = otel.Tracer("go.rtnl.ai/endeavor/pkg/oauth")

// Coordinates reusable OAuth clients and durable browser flows.
type FlowManager struct {
	storage     store.Storage
	flows       store.FlowStore
	oauthClient *http.Client
	policy      oauthhttp.Policy
}

// Constructs a runtime whose outbound policy is derived from trusted origin
// configuration.
func newFlowManager(storage store.Storage, flows store.FlowStore, origin string) *FlowManager {
	policy := oauthhttp.New(origin)
	return &FlowManager{
		storage:     storage,
		flows:       flows,
		oauthClient: policy.ProtocolClient(),
		policy:      policy,
	}
}
