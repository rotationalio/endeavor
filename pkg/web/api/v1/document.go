package api

import (
	"time"

	"github.com/rotationalio/endeavor/pkg/enum"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

const (
	previewLength = 100
)

type Document struct {
	ID          ulid.ULID     `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description,omitempty"`
	MimeType    enum.MimeType `json:"mime_type"`
	Size        int64         `json:"size,omitempty"`
	Content     string        `json:"content,omitempty"`
	Preview     string        `json:"preview,omitempty"`
	Created     time.Time     `json:"created,omitempty"`
	Modified    time.Time     `json:"modified,omitempty"`
}

type DocumentList struct {
	Page      *Page       `json:"page"`
	Documents []*Document `json:"documents"`
}

type DocumentListQuery struct {
	PageQuery
}

func NewDocument(d *models.Document) (document *Document, err error) {
	document = &Document{
		ID:          d.ID,
		Name:        d.Name,
		Description: d.Description,
		MimeType:    d.MimeType,
		Size:        d.Size,
		Content:     string(d.Content),
		Created:     d.Created,
		Modified:    d.Modified,
	}

	return document, nil
}

func NewDocumentList(docs []*models.Document) (out *DocumentList, err error) {
	out = &DocumentList{
		Documents: make([]*Document, 0, len(docs)),
	}

	for _, d := range docs {
		doc := &Document{
			ID:          d.ID,
			Name:        d.Name,
			Description: d.Description,
			MimeType:    d.MimeType,
			Size:        d.Size,
			Created:     d.Created,
			Modified:    d.Modified,
		}

		// Include preview in the list view
		doc.Preview = string(d.Content)[:previewLength]
		out.Documents = append(out.Documents, doc)
	}

	return out, nil
}

func (d *Document) Model() *models.Document {
	if d == nil {
		return nil
	}

	return &models.Document{
		BaseModel: models.BaseModel{
			ID:       d.ID,
			Created:  d.Created,
			Modified: d.Modified,
		},
		Name:        d.Name,
		Description: d.Description,
		MimeType:    d.MimeType,
		Size:        d.Size,
		Content:     []byte(d.Content),
	}
}

func (d *Document) Validate(create bool) (err error) {
	if create {
		if !d.ID.IsZero() {
			err = ValidationError(err, ReadOnlyField("id"))
		}

		if d.Content == "" {
			err = ValidationError(err, MissingField("content"))
		}
	}

	if d.Name == "" {
		err = ValidationError(err, MissingField("name"))
	}

	return err
}
