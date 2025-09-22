package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (t *Transaction) CreateWorkflow(ctx context.Context, in *models.Workflow) (err error) {
	return nil
}

func (s *Store) CreateWorkflow(ctx context.Context, in *models.Workflow) (err error) {
	return nil
}

func (t *Transaction) GetWorkflow(ctx context.Context, id ulid.ULID) (out *models.Workflow, err error) {
	return nil, nil
}

func (s *Store) GetWorkflow(ctx context.Context, id ulid.ULID) (out *models.Workflow, err error) {
	return nil, nil
}

func (t *Transaction) ListWorkflows(ctx context.Context, page *models.ULIDCursor) (out *models.WorkflowPage, err error) {
	return nil, nil
}

func (s *Store) ListWorkflows(ctx context.Context, page *models.ULIDCursor) (out *models.WorkflowPage, err error) {
	return nil, nil
}

func (t *Transaction) UpdateWorkflow(ctx context.Context, in *models.Workflow) (err error) {
	return nil
}

func (s *Store) UpdateWorkflow(ctx context.Context, in *models.Workflow) (err error) {
	return nil
}

func (t *Transaction) DeleteWorkflow(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}

func (s *Store) DeleteWorkflow(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}
