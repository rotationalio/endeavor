package mock

import (
	"context"

	"github.com/rotationalio/endeavor/pkg/store/dsn"
	"github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/kv/txn"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Store implements an in-memory key-value store for testing purposes.
type Store struct {
	documents map[ulid.ULID]*models.Document
}

func Open(uri *dsn.DSN) (*Store, error) {
	store := &Store{
		documents: make(map[ulid.ULID]*models.Document),
	}
	return store, nil
}

func (s *Store) Begin(writeable bool) (txn.Txn, error) {
	return &Transaction{
		s: s,
	}, nil
}

func (s *Store) Close() error {
	return nil
}

func (s *Store) Reset() {
	s.documents = make(map[ulid.ULID]*models.Document)
}

func (s *Store) SetDocumentFixture(doc *models.Document) {
	if doc.ID.IsZero() {
		doc.ID = ulid.Make()
	}
	s.documents[doc.ID] = doc
}

func (s *Store) CreateDocument(ctx context.Context, doc *models.Document) error {
	doc.ID = ulid.Make()
	s.documents[doc.ID] = doc
	return nil
}

func (s *Store) GetDocument(ctx context.Context, id ulid.ULID) (*models.Document, error) {
	if doc, exists := s.documents[id]; exists {
		return doc, nil
	}
	return nil, errors.ErrNotFound
}

func (s *Store) ListDocuments(ctx context.Context) ([]*models.Document, error) {
	docs := make([]*models.Document, 0, len(s.documents))
	for _, doc := range s.documents {
		docs = append(docs, doc)
	}
	return docs, nil
}

func (s *Store) UpdateDocument(ctx context.Context, doc *models.Document) error {
	if _, exists := s.documents[doc.ID]; !exists {
		return errors.ErrNotFound
	}
	s.documents[doc.ID] = doc
	return nil
}

func (s *Store) DeleteDocument(ctx context.Context, id ulid.ULID) error {
	if _, exists := s.documents[id]; !exists {
		return errors.ErrNotFound
	}
	delete(s.documents, id)
	return nil
}
