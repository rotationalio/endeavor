//go:build honu

package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCP Resource Transaction Methods
//===========================================================================

func (t *Tx) ListMCPResources(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPResourcePage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateMCPResource(*models.MCPResource) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveMCPResource(ulid.ULID) (*models.MCPResource, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateMCPResource(*models.MCPResource) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteMCPResource(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// MCP Resource Store Methods
//===========================================================================

func (s *Store) ListMCPResources(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPResourcePage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateMCPResource(context.Context, *models.MCPResource) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveMCPResource(context.Context, ulid.ULID) (*models.MCPResource, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateMCPResource(context.Context, *models.MCPResource) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteMCPResource(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
