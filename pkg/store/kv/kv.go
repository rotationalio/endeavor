package kv

import (
	"context"
	"fmt"
	"io"

	"github.com/rotationalio/endeavor/pkg/store/dsn"
	"github.com/rotationalio/endeavor/pkg/store/kv/bolt"
	"github.com/rotationalio/endeavor/pkg/store/kv/mock"
	"github.com/rotationalio/endeavor/pkg/store/kv/txn"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

// Open a key-value store with the specified URI.
func Open(databaseURL string) (s Store, err error) {
	var uri *dsn.DSN
	if uri, err = dsn.Parse(databaseURL); err != nil {
		return nil, err
	}

	switch uri.Scheme {
	case dsn.Bolt:
		return bolt.Open(uri)
	case dsn.Mock:
		return mock.Open(uri)
	default:
		return nil, fmt.Errorf("unhandled database scheme %q", uri.Scheme)
	}
}

// Store is an interface to support key-value storage operations. The BeginTx method
// allows access to transaction methods.
type Store interface {
	io.Closer
	DocumentStore
	AgentStore
	WorkflowStore
	Begin(writeable bool) (txn.Txn, error)
}

// DocumentStore is an interface for storing and retrieving documents.
type DocumentStore interface {
	// Create a new document in the store.
	CreateDocument(ctx context.Context, doc *models.Document) error

	// Get a document by its ID.
	GetDocument(ctx context.Context, id ulid.ULID) (*models.Document, error)

	// ListDocuments retrieves all documents in the store.
	ListDocuments(ctx context.Context) ([]*models.Document, error)

	// Update an existing document in the store.
	UpdateDocument(ctx context.Context, doc *models.Document) error

	// Delete a document by its ID.
	DeleteDocument(ctx context.Context, id ulid.ULID) error
}

// AgentStore is an interface for storing and retrieving agents.
type AgentStore interface {
	// Create a new agent in the store.
	CreateAgent(ctx context.Context, agent *models.Agent) error

	// Get an agent by its ID.
	GetAgent(ctx context.Context, id ulid.ULID) (*models.Agent, error)

	// ListAgents retrieves all agents in the store.
	ListAgents(ctx context.Context, page *models.ULIDCursor) (*models.AgentPage, error)

	// Update an existing agent in the store.
	UpdateAgent(ctx context.Context, agent *models.Agent) error

	// Delete an agent by its ID.
	DeleteAgent(ctx context.Context, id ulid.ULID) error
}

// WorkflowStore is an interface for storing and retrieving workflows.
type WorkflowStore interface {
	// Create a new workflow in the store.
	CreateWorkflow(ctx context.Context, workflow *models.Workflow) error

	// Get a workflow by its ID.
	GetWorkflow(ctx context.Context, id ulid.ULID) (*models.Workflow, error)

	// ListWorkflows retrieves all workflows for an agent.
	ListWorkflows(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (*models.WorkflowPage, error)

	// Update an existing workflow in the store.
	UpdateWorkflow(ctx context.Context, workflow *models.Workflow) error

	// Delete a workflow by its ID.
	DeleteWorkflow(ctx context.Context, id ulid.ULID) error
}

var (
	_ txn.Txn = &bolt.Transaction{}
)
