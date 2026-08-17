package oauth

import (
	"go.opentelemetry.io/otel"
	store "go.rtnl.ai/endeavor/pkg/store/oauth"
)

var tracer = otel.Tracer("go.rtnl.ai/endeavor/pkg/oauth")

// FlowManager coordinates reusable OAuth clients and durable browser flows.
type FlowManager struct {
	storage store.Storage
	flows   store.FlowStore
}

// NewFlowManager constructs a FlowManager over the supplied persistence ports.
func NewFlowManager(storage store.Storage, flows store.FlowStore) *FlowManager {
	return &FlowManager{
		storage: storage,
		flows:   flows,
	}
}
