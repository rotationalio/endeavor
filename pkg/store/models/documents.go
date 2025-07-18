package models

import (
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
	Content     []byte        `json:"content"`      // The content of the document in bytes
}
