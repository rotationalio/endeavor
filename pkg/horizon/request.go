package horizon

import (
	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	"go.rtnl.ai/endeavor/pkg/horizon/params"
)

// Request is meant to generalize all task parameters that are being sent in a single
// call to the LLM. The request should have any and all fields that any api request
// the runner might make can use. Not all request fields will be used by all runners.
type Request struct {
	Model        string                        // The name of the model that the backend will use directly.
	Params       *params.Params                // Parameters to modify model behavior and set on outgoing API requests
	Input        []Message                     // The input text messages to send to the LLM
	Attachments  []*Attachment                 // Any files, images, links, etc. that are attached to the request
	OutputSchema *Schema                       // The schema of the output to return from the LLM
	Tools        []capabilities.ToolDefinition // Capability tools advertised to the model.
}

// A message is a single message sent to the LLM as part of a request.
type Message struct {
	Role        Role                      `json:"role"`                  // The role of the message sender.
	Content     string                    `json:"content"`               // The rendered content of the message.
	Status      string                    `json:"status"`                // Any of "in_progress", "completed", "incomplete".
	Phase       string                    `json:"phase"`                 // Any of "commentary", "final_answer".
	Type        string                    `json:"type"`                  // Should be "message".
	ToolCalls   []capabilities.ToolCall   `json:"tool_calls,omitzero"`   // Assistant tool calls associated with the message.
	ToolResults []capabilities.ToolResult `json:"tool_results,omitzero"` // Results associated with prior tool calls.
}
