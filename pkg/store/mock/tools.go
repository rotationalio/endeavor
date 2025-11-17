package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Tool Transaction Methods
//===========================================================================

func (t *Tx) ListTools(*models.ULIDCursor) (*models.ToolPage, error) {
	return nil, nil
}

func (t *Tx) CreateTool(*models.Tool) error {
	return nil
}

func (t *Tx) RetrieveTool(any) (*models.Tool, error) {
	return nil, nil
}

func (t *Tx) UpdateTool(*models.Tool) error {
	return nil
}

func (t *Tx) DeleteTool(ulid.ULID) error {
	return nil
}

//===========================================================================
// Tool Store Methods
//===========================================================================

func (s *Store) ListTools(context.Context, *models.ULIDCursor) (*models.ToolPage, error) {
	return nil, nil
}

func (s *Store) CreateTool(context.Context, *models.Tool) error {
	return nil
}

func (s *Store) RetrieveTool(ctx context.Context, identifier any) (out *models.Tool, err error) {
	return nil, nil
}

func (s *Store) UpdateTool(context.Context, *models.Tool) error {
	return nil
}

func (s *Store) DeleteTool(context.Context, ulid.ULID) error {
	return nil
}
