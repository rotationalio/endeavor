package capabilities

import (
	"context"
	"encoding/json"

	"go.rtnl.ai/ulid"
)

// ResourceProvider exposes selected resources that can be read on demand.
//
// TODO: Implement resource resolution and reading when Horizon has a concrete resource consumer.
type ResourceProvider interface {
	ListResources(context.Context) ([]ResourceDefinition, error)
	ReadResource(context.Context, ResourceRequest) (ResourceResult, error)
}

// ResourceDefinition describes a resource available to a task.
type ResourceDefinition struct {
	ID            ulid.ULID
	IntegrationID ulid.ULID
	URI           string
	Name          string
	Description   string
	MIMEType      string
	Size          *int64
}

// ResourceRequest identifies a resource by URI.
type ResourceRequest struct {
	URI string
}

// ResourceResult contains text or binary resource data.
type ResourceResult struct {
	URI      string
	MIMEType string
	Text     string
	Data     []byte
	Metadata map[string]any
	Content  json.RawMessage
}
