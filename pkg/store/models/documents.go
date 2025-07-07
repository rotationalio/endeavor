package models

import (
	"encoding/base64"
	"encoding/json"

	"github.com/rotationalio/endeavor/pkg/enum"
)

// Documents are objects that are too bulky to be stored directly within test cases.
// Documents support RAG-style retrieval and can be referenced by test cases.
// The content is currently a string to support JSON serialization.
type Document struct {
	BaseModel
	Name        string        `json:"name"`         // Name of the document
	Description string        `json:"description:"` // Brief description of the document
	MimeType    enum.MimeType `json:"mimetype"`     // MIME type of the document (e.g. text/plain, application/pdf)
	Size        int64         `json:"size"`         // Size of the document in bytes
	Content     string        `json:"content"`      // The content of the document as a base64-encoded string
}

func (d Document) MarshalJSON() (data []byte, err error) {
	// Ensure content is base64-encoded
	d.Content = base64.StdEncoding.EncodeToString([]byte(d.Content))
	return json.Marshal(d)
}

func (d *Document) UnmarshalJSON(data []byte) (err error) {
	if err = json.Unmarshal(data, d); err != nil {
		return err
	}

	// Decode content from base64
	var content []byte
	if content, err = base64.StdEncoding.DecodeString(d.Content); err != nil {
		return err
	}
	d.Content = string(content)

	return nil
}
