package horizon

import (
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/params"
)

type Request struct {
	Model  string
	Params *params.Params
}

// Input is the data that we get from the Endeavor user. The data should be the context
// that we pass to the renderer to generate messages, and any attachments are used for
// multi-modal media types and attachments. The input should start a generation request
// but will not contain intermediate messages such as tool calls, use the Message type
// internerally for this purpose.
type Input struct {
	Data        map[string]any
	Attachments []Attachment
}

type Attachment struct {
	MimeType enum.MimeType
	Filename string
}

// The type of input that can be passed directly to the LLM.
type LLMInput interface {
	~string | Message | []Message
}

type Message struct {
	Role    enum.RoleType `json:"role"`
	Content string        `json:"content"`
}
