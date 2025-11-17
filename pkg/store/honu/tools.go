package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Tool Transaction Methods
//===========================================================================

func (t *Tx) ListTools(*models.ULIDCursor) (*models.ToolPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateTool(*models.Tool) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveTool(any) (*models.Tool, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateTool(*models.Tool) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteTool(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// Tool Store Methods
//===========================================================================

func (s *Store) ListTools(context.Context, *models.ULIDCursor) (*models.ToolPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateTool(context.Context, *models.Tool) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveTool(context.Context, any) (*models.Tool, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateTool(context.Context, *models.Tool) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteTool(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
