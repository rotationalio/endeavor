package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCP Resource Transaction Methods
//===========================================================================

func (t *Tx) ListMCPResources(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPResourcePage, error) {
	return nil, nil
}

func (t *Tx) CreateMCPResource(*models.MCPResource) error {
	return nil
}

func (t *Tx) RetrieveMCPResource(ulid.ULID) (*models.MCPResource, error) {
	return nil, nil
}

func (t *Tx) UpdateMCPResource(*models.MCPResource) error {
	return nil
}

func (t *Tx) DeleteMCPResource(ulid.ULID) error {
	return nil
}

//===========================================================================
// MCP Resource Store Methods
//===========================================================================

func (s *Store) ListMCPResources(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPResourcePage, error) {
	return nil, nil
}

func (s *Store) CreateMCPResource(context.Context, *models.MCPResource) error {
	return nil
}

func (s *Store) RetrieveMCPResource(context.Context, ulid.ULID) (*models.MCPResource, error) {
	return nil, nil
}

func (s *Store) UpdateMCPResource(context.Context, *models.MCPResource) error {
	return nil
}

func (s *Store) DeleteMCPResource(context.Context, ulid.ULID) error {
	return nil
}
