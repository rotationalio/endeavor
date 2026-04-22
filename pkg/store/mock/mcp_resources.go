package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCPResource Transaction methods
//===========================================================================

func (t *Tx) ListMCPResources(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPResourcePage, error) {
	mustOn("OnListMCPResources", t.OnListMCPResources)
	return t.OnListMCPResources(integrationID, page)
}

func (t *Tx) CreateMCPResource(in *models.MCPResource) error {
	mustOn("OnCreateMCPResource", t.OnCreateMCPResource)
	return t.OnCreateMCPResource(in)
}

func (t *Tx) RetrieveMCPResource(id ulid.ULID) (*models.MCPResource, error) {
	mustOn("OnRetrieveMCPResource", t.OnRetrieveMCPResource)
	return t.OnRetrieveMCPResource(id)
}

func (t *Tx) UpdateMCPResource(in *models.MCPResource) error {
	mustOn("OnUpdateMCPResource", t.OnUpdateMCPResource)
	return t.OnUpdateMCPResource(in)
}

func (t *Tx) DeleteMCPResource(id ulid.ULID) error {
	mustOn("OnDeleteMCPResource", t.OnDeleteMCPResource)
	return t.OnDeleteMCPResource(id)
}

//===========================================================================
// MCPResource Store methods
//===========================================================================

func (s *Store) ListMCPResources(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPResourcePage, error) {
	mustOn("OnListMCPResources", s.OnListMCPResources)
	return s.OnListMCPResources(ctx, integrationID, page)
}

func (s *Store) CreateMCPResource(ctx context.Context, in *models.MCPResource) error {
	mustOn("OnCreateMCPResource", s.OnCreateMCPResource)
	return s.OnCreateMCPResource(ctx, in)
}

func (s *Store) RetrieveMCPResource(ctx context.Context, id ulid.ULID) (*models.MCPResource, error) {
	mustOn("OnRetrieveMCPResource", s.OnRetrieveMCPResource)
	return s.OnRetrieveMCPResource(ctx, id)
}

func (s *Store) UpdateMCPResource(ctx context.Context, in *models.MCPResource) error {
	mustOn("OnUpdateMCPResource", s.OnUpdateMCPResource)
	return s.OnUpdateMCPResource(ctx, in)
}

func (s *Store) DeleteMCPResource(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteMCPResource", s.OnDeleteMCPResource)
	return s.OnDeleteMCPResource(ctx, id)
}
