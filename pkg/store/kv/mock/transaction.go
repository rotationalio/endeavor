package mock

import (
	"context"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

type Transaction struct {
	s *Store
}

func (t *Transaction) Commit() error {
	return nil
}

func (t *Transaction) Rollback() error {
	return nil
}

func (t *Transaction) Close() error {
	return nil
}

func (t *Transaction) CreateDocument(ctx context.Context, doc *models.Document) error {
	return t.s.CreateDocument(ctx, doc)
}

func (t *Transaction) GetDocument(ctx context.Context, id ulid.ULID) (*models.Document, error) {
	return t.s.GetDocument(ctx, id)
}

func (t *Transaction) ListDocuments(ctx context.Context) ([]*models.Document, error) {
	return t.s.ListDocuments(ctx)
}

func (t *Transaction) UpdateDocument(ctx context.Context, doc *models.Document) error {
	return t.s.UpdateDocument(ctx, doc)
}

func (t *Transaction) DeleteDocument(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteDocument(ctx, id)
}

func (t *Transaction) CreateAgent(ctx context.Context, agent *models.Agent) error {
	return t.s.CreateAgent(ctx, agent)
}

func (t *Transaction) GetAgent(ctx context.Context, id ulid.ULID) (*models.Agent, error) {
	return t.s.GetAgent(ctx, id)
}

func (t *Transaction) ListAgents(ctx context.Context, page *models.ULIDCursor) (*models.AgentPage, error) {
	return t.s.ListAgents(ctx, page)
}

func (t *Transaction) UpdateAgent(ctx context.Context, agent *models.Agent) error {
	return t.s.UpdateAgent(ctx, agent)
}

func (t *Transaction) DeleteAgent(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteAgent(ctx, id)
}

func (t *Transaction) CreateWorkflow(ctx context.Context, workflow *models.Workflow) error {
	return t.s.CreateWorkflow(ctx, workflow)
}

func (t *Transaction) GetWorkflow(ctx context.Context, id ulid.ULID) (*models.Workflow, error) {
	return t.s.GetWorkflow(ctx, id)
}

func (t *Transaction) ListWorkflows(ctx context.Context, agentID ulid.ULID, page *models.ULIDCursor) (*models.WorkflowPage, error) {
	return t.s.ListWorkflows(ctx, agentID, page)
}

func (t *Transaction) UpdateWorkflow(ctx context.Context, workflow *models.Workflow) error {
	return t.s.UpdateWorkflow(ctx, workflow)
}

func (t *Transaction) DeleteWorkflow(ctx context.Context, id ulid.ULID) error {
	return t.s.DeleteWorkflow(ctx, id)
}
