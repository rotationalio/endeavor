package ai

import "go.rtnl.ai/endeavor/pkg/horizon"

// ChatMessage is one turn in a chat. Use Content alone for plain text, or Parts for multimodal input/output.
// When len(Parts) > 0, adapters encode Parts to the wire; Content may still hold a fallback string.
type ChatMessage struct {
	Role       horizon.Role  // The role of the message sender (e.g. system, user, assistant, tool, developer).
	Content    string        // Plain-text body when Parts is empty.
	Parts      []ContentPart // Multimodal segments; when non-empty, they drive the wire content array.
	Refusal    string        // Model refusal text when the provider returns it.
	ToolCalls  []*ToolCall   // Tool calls when FinishReason is "tool_calls".
	ToolCallID string        // Tool message: id of the tool call this message answers.
}
