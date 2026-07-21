package horizon

import (
	"go.rtnl.ai/endeavor/pkg/horizon/media"
	"go.rtnl.ai/endeavor/pkg/horizon/params"
)

// Request is meant to generalize all task parameters that are being sent in a single
// call to the LLM. The request should have any and all fields that any api request
// the runner might make can use. Not all request fields will be used by all runners.
type Request struct {
	Model        string         // The name of the model that the backend will use directly.
	Params       *params.Params // Parameters to modify model behavior and set on outgoing API requests
	Input        []Message      // The input text messages to send to the LLM
	Attachments  []*Attachment  // Any files, images, links, etc. that are attached to the request
	OutputSchema *Schema        // The schema of the output to return from the LLM
}

// A message is a single message sent to the LLM as part of a request.
type Message struct {
	Role    Role   // The role of the message sender (e.g. system, user, assistant, tool, developer).
	Content string // The rendered content of the message.
	Status  string // Any of "in_progress", "completed", "incomplete".
	Phase   string // Any of "commentary", "final_answer".
	Type    string // Should be "message"
}

// An attachment is a file, image, link, etc. that is attached to a request.
type Attachment struct {
	MimeType media.Type // The MIME type of the attachment.
	Filename string     // The filename of the attachment.
	URL      string     // The URI of the attachment, either a remote URL or a base64 encoded data URL.
}
