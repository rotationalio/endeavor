package horizon

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"

	"go.rtnl.ai/endeavor/pkg/horizon/capabilities"
	"go.rtnl.ai/endeavor/pkg/horizon/media"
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

// An attachment is a file, image, link, etc. that is attached to a request.
type Attachment struct {
	MimeType media.Type `json:"media_type"` // The MIME type of the attachment.
	Filename string     `json:"filename"`   // The filename of the attachment.
	URL      string     `json:"url"`        // The URI of the attachment, either a remote URL or a base64 encoded data URL.
}

// Download the attachment data from the URL and return the string.
// TODO: Handle media grants for attachments served via the media serve.
func (a *Attachment) Text() (_ string, err error) {
	resp, err := http.Get(a.URL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to download attachment: %s", resp.Status)
	}

	var body []byte
	if body, err = io.ReadAll(resp.Body); err != nil {
		return "", err
	}

	return string(body), nil
}

// Return a base64 encoded URI for the attachment data for text attachments.
func (a *Attachment) Base64URI() (string, error) {
	var text string
	if text, err = a.Text(); err != nil {
		return "", err
	}
	return "data:" + a.MimeType.String() + ";base64," + base64.StdEncoding.EncodeToString([]byte(text)), nil
}
