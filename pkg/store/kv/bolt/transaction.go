package bolt

import (
	"context"
	"encoding/json"
	"time"

	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/kv/namespace"
	"github.com/rotationalio/endeavor/pkg/store/kv/txn"
	"github.com/rotationalio/endeavor/pkg/store/models"
	bolt "go.etcd.io/bbolt"
	"go.rtnl.ai/ulid"
)

// Transaction implements the store.Tx interface with a Bolt backend so that multiple
// database operations can be performed in a single transaction.
type Transaction struct {
	tx        *bolt.Tx
	writeable bool
}

func (s *Store) Begin(writeable bool) (txn.Txn, error) {
	return s.BeginTx(writeable)
}

// Start a new Transaction
func (s *Store) BeginTx(writeable bool) (*Transaction, error) {
	tx, err := s.db.Begin(writeable)
	if err != nil {
		return nil, err
	}
	return &Transaction{tx: tx, writeable: writeable}, nil
}

// Commit the transaction
func (t *Transaction) Commit() error {
	// In bolt, only read-write transactions can be committed. Read-only transactions
	// should be rolled back.
	if t.writeable {
		return t.tx.Commit()
	} else {
		return t.tx.Rollback()
	}
}

// Rollback the transaction
func (t *Transaction) Rollback() error {
	return t.tx.Rollback()
}

// Close the transaction
func (t *Transaction) Close() error {
	t.tx = nil
	return nil
}

//============================================================================
// Document methods
//============================================================================

func (t *Transaction) ListDocuments(ctx context.Context) (out []*models.Document, err error) {
	out = make([]*models.Document, 0)

	var bucket *bolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Documents)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	bucket.ForEach(func(k, v []byte) error {
		doc := &models.Document{}
		if err = json.Unmarshal(v, doc); err != nil {
			return err
		}

		out = append(out, doc)
		return nil
	})

	return out, nil
}

func (t *Transaction) CreateDocument(ctx context.Context, in *models.Document) (err error) {
	in.ID = ulid.Make()
	in.Created = time.Now()
	in.Modified = in.Created

	// Marshal the document into bytes
	var data []byte
	if data, err = json.Marshal(in); err != nil {
		return err
	}

	// Store the document in the database
	var bucket *bolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Documents)); bucket == nil {
		return dberr.ErrNotFound
	}

	return bucket.Put(in.ID[:], data)
}

func (t *Transaction) GetDocument(ctx context.Context, id ulid.ULID) (out *models.Document, err error) {
	out = &models.Document{}

	var bucket *bolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Documents)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	// Fetch the document by ID
	var data []byte
	if data = bucket.Get(id[:]); data == nil {
		return nil, dberr.ErrNotFound
	}

	// Unmarshal the document data
	if err = json.Unmarshal(data, out); err != nil {
		return nil, err
	}

	return out, nil
}

func (t *Transaction) UpdateDocument(ctx context.Context, in *models.Document) (err error) {
	in.Modified = time.Now()

	// Marshal the document into bytes
	var data []byte
	if data, err = json.Marshal(in); err != nil {
		return err
	}

	// Store the document in the database
	var bucket *bolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Documents)); bucket == nil {
		return dberr.ErrNotFound
	}

	if err = bucket.Put(in.ID[:], data); err != nil {
		return err
	}

	return nil
}

func (t *Transaction) DeleteDocument(ctx context.Context, id ulid.ULID) (err error) {
	var bucket *bolt.Bucket
	if bucket = t.tx.Bucket([]byte(namespace.Documents)); bucket == nil {
		return dberr.ErrNotFound
	}

	if err = bucket.Delete(id[:]); err != nil {
		return err
	}

	// Check if the document still exists
	if data := bucket.Get(id[:]); data != nil {
		return dberr.ErrNotFound
	}

	return nil
}

func (t *Transaction) ListAgents(ctx context.Context) (out []*models.Agent, err error) {
	return nil, nil
}

func (t *Transaction) CreateAgent(ctx context.Context, in *models.Agent) (err error) {
	return nil
}

func (t *Transaction) GetAgent(ctx context.Context, id ulid.ULID) (out *models.Agent, err error) {
	return nil, nil
}

func (t *Transaction) UpdateAgent(ctx context.Context, in *models.Agent) (err error) {
	return nil
}

func (t *Transaction) DeleteAgent(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}

func (t *Transaction) ListWorkflows(ctx context.Context, id ulid.ULID) (out []*models.Workflow, err error) {
	return nil, nil
}

func (t *Transaction) CreateWorkflow(ctx context.Context, in *models.Workflow) (err error) {
	return nil
}

func (t *Transaction) GetWorkflow(ctx context.Context, id ulid.ULID) (out *models.Workflow, err error) {
	return nil, nil
}

func (t *Transaction) UpdateWorkflow(ctx context.Context, in *models.Workflow) (err error) {
	return nil
}

func (t *Transaction) DeleteWorkflow(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}
