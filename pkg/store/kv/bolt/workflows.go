package bolt

import (
	"context"

	"github.com/rotationalio/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (s *Store) CreateWorkflow(ctx context.Context, in *models.Workflow) (err error) {
	return nil
}

func (s *Store) GetWorkflow(ctx context.Context, id ulid.ULID) (out *models.Workflow, err error) {
	return nil, nil
}

func (s *Store) ListWorkflows(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.WorkflowPage, err error) {
	return nil, nil
}

func (s *Store) UpdateWorkflow(ctx context.Context, in *models.Workflow) (err error) {
	return nil
}

func (s *Store) DeleteWorkflow(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}
