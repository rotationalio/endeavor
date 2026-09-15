package horizon

import (
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"go.rtnl.ai/endeavor/pkg/horizon/media"
)

// An attachment is a non-json data payload that can be attached to LLM requests and
// produced by LLM responses. Attachments are typically in two forms: raw data or a URL
// And the Attachment has to handle both of these cases.
type Attachment struct {
	MimeType media.Type `json:"media_type"` // The MIME type of the attachment.
	Filename string     `json:"filename"`   // The filename of the attachment.

	data   []byte                 // The raw data of the attachment, if available
	url    *url.URL               // The URL of the attachment, if available
	onData AttachmentDataCallback // Called to load the data of the attachment
	onURL  AttachmentURLCallback  // Called to obtain the URL of the attachment
}

// Used to load the data of the attachment
type AttachmentDataCallback func() ([]byte, error)

// Used to obtain the URL of the attachment
type AttachmentURLCallback func() (*url.URL, error)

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
