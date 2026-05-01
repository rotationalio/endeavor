package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCPResource Transaction methods
//===========================================================================

func (t *Tx) ListMCPResources(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPResourcePage, error) {
	t.incCall("ListMCPResources")
	mustOn("OnListMCPResources", t.OnListMCPResources)
	return t.OnListMCPResources(integrationID, page)
}

func (t *Tx) CreateMCPResource(in *models.MCPResource) error {
	t.incCall("CreateMCPResource")
	mustOn("OnCreateMCPResource", t.OnCreateMCPResource)
	return t.OnCreateMCPResource(in)
}

func (t *Tx) RetrieveMCPResource(id ulid.ULID) (*models.MCPResource, error) {
	t.incCall("RetrieveMCPResource")
	mustOn("OnRetrieveMCPResource", t.OnRetrieveMCPResource)
	return t.OnRetrieveMCPResource(id)
}

func (t *Tx) UpdateMCPResource(in *models.MCPResource) error {
	t.incCall("UpdateMCPResource")
	mustOn("OnUpdateMCPResource", t.OnUpdateMCPResource)
	return t.OnUpdateMCPResource(in)
}

func (t *Tx) DeleteMCPResource(id ulid.ULID) error {
	t.incCall("DeleteMCPResource")
	mustOn("OnDeleteMCPResource", t.OnDeleteMCPResource)
	return t.OnDeleteMCPResource(id)
}

//===========================================================================
// MCPResource Store methods
//===========================================================================

func (s *Store) ListMCPResources(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPResourcePage, error) {
	s.incCall("ListMCPResources")
	fn, _ := s.takeOn("OnListMCPResources").(func(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPResourcePage, error))
	mustOn("OnListMCPResources", fn)
	return fn(ctx, integrationID, page)
}

func (s *Store) CreateMCPResource(ctx context.Context, in *models.MCPResource) error {
	s.incCall("CreateMCPResource")
	fn, _ := s.takeOn("OnCreateMCPResource").(func(context.Context, *models.MCPResource) error)
	mustOn("OnCreateMCPResource", fn)
	return fn(ctx, in)
}

func (s *Store) RetrieveMCPResource(ctx context.Context, id ulid.ULID) (*models.MCPResource, error) {
	s.incCall("RetrieveMCPResource")
	fn, _ := s.takeOn("OnRetrieveMCPResource").(func(context.Context, ulid.ULID) (*models.MCPResource, error))
	mustOn("OnRetrieveMCPResource", fn)
	return fn(ctx, id)
}

func (s *Store) UpdateMCPResource(ctx context.Context, in *models.MCPResource) error {
	s.incCall("UpdateMCPResource")
	fn, _ := s.takeOn("OnUpdateMCPResource").(func(context.Context, *models.MCPResource) error)
	mustOn("OnUpdateMCPResource", fn)
	return fn(ctx, in)
}

func (s *Store) DeleteMCPResource(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteMCPResource")
	fn, _ := s.takeOn("OnDeleteMCPResource").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteMCPResource", fn)
	return fn(ctx, id)
}
