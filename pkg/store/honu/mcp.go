package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCP Server Transaction Methods
//===========================================================================

func (t *Tx) ListMCPServers(*models.ULIDCursor) (*models.MCPServerPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateMCPServer(*models.MCPServer) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveMCPServer(ulid.ULID) (*models.MCPServer, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateMCPServer(*models.MCPServer) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteMCPServer(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// MCP Server Store Methods
//===========================================================================

func (s *Store) ListMCPServers(context.Context, *models.ULIDCursor) (*models.MCPServerPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateMCPServer(context.Context, *models.MCPServer) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveMCPServer(context.Context, ulid.ULID) (*models.MCPServer, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateMCPServer(context.Context, *models.MCPServer) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteMCPServer(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
