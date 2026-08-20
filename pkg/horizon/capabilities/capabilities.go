package capabilities

import "encoding/json"

// Provider is the generic capability boundary returned to task
// consumers. It embeds the tool provider so callers can use List and Invoke
// directly. Prompts and resources can be added here when they have consumers.
//
// TODO: Add prompt and resource accessors when Horizon has consumers for them.
type Provider interface {
	ToolsProvider
}

// Content is one provider-independent result content item.
//
// TODO: Define the final multimodal representation when Horizon consumes images, audio, and embedded resources.
type Content struct {
	Type string
	Text string
	Data json.RawMessage
}
