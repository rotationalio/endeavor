package capabilities

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/horizon/types"
	"go.rtnl.ai/ulid"
)

// PromptProvider exposes reusable prompt templates independently from
// callable tools.
//
// TODO: Implement prompt resolution and execution when Horizon has a concrete prompt consumer.
type PromptProvider interface {
	ListPrompts(context.Context) ([]PromptDefinition, error)
	GetPrompt(context.Context, PromptRequest) (PromptResult, error)
}

// PromptDefinition describes a prompt template that can be selected.
type PromptDefinition struct {
	PromptID      ulid.ULID
	IntegrationID ulid.ULID
	Name          string
	Description   string
	Arguments     []PromptArgument
}

// PromptArgument describes one value accepted by a prompt template.
type PromptArgument struct {
	Name        string
	Description string
	Required    bool
}

// PromptRequest identifies a prompt and supplies its arguments.
type PromptRequest struct {
	Name      string
	Arguments map[string]string
}

// PromptResult contains the messages produced by a prompt template.
type PromptResult struct {
	Messages []PromptMessage
	Metadata map[string]any
}

// PromptMessage is one provider-neutral prompt message.
type PromptMessage struct {
	Role    types.Role
	Content []Content
}
