//go:build honu

package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCP Tool Transaction Methods
//===========================================================================

func (t *Tx) ListMCPTools(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPToolPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateMCPTool(*models.MCPTool) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveMCPTool(ulid.ULID) (*models.MCPTool, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateMCPTool(*models.MCPTool) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteMCPTool(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// MCP Tool Store Methods
//===========================================================================

func (s *Store) ListMCPTools(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPToolPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateMCPTool(context.Context, *models.MCPTool) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveMCPTool(context.Context, ulid.ULID) (*models.MCPTool, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateMCPTool(context.Context, *models.MCPTool) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteMCPTool(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
