package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCPTool Transaction methods
//===========================================================================

func (t *Tx) ListMCPTools(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPToolPage, error) {
	t.incCall("ListMCPTools")
	mustOn("OnListMCPTools", t.OnListMCPTools)
	return t.OnListMCPTools(integrationID, page)
}

func (t *Tx) CreateMCPTool(in *models.MCPTool) error {
	t.incCall("CreateMCPTool")
	mustOn("OnCreateMCPTool", t.OnCreateMCPTool)
	return t.OnCreateMCPTool(in)
}

func (t *Tx) RetrieveMCPTool(id ulid.ULID) (*models.MCPTool, error) {
	t.incCall("RetrieveMCPTool")
	mustOn("OnRetrieveMCPTool", t.OnRetrieveMCPTool)
	return t.OnRetrieveMCPTool(id)
}

func (t *Tx) UpdateMCPTool(in *models.MCPTool) error {
	t.incCall("UpdateMCPTool")
	mustOn("OnUpdateMCPTool", t.OnUpdateMCPTool)
	return t.OnUpdateMCPTool(in)
}

func (t *Tx) DeleteMCPTool(id ulid.ULID) error {
	t.incCall("DeleteMCPTool")
	mustOn("OnDeleteMCPTool", t.OnDeleteMCPTool)
	return t.OnDeleteMCPTool(id)
}

//===========================================================================
// MCPTool Store methods
//===========================================================================

func (s *Store) ListMCPTools(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPToolPage, error) {
	s.incCall("ListMCPTools")
	fn, _ := s.takeOn("OnListMCPTools").(func(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPToolPage, error))
	mustOn("OnListMCPTools", fn)
	return fn(ctx, integrationID, page)
}

func (s *Store) CreateMCPTool(ctx context.Context, in *models.MCPTool) error {
	s.incCall("CreateMCPTool")
	fn, _ := s.takeOn("OnCreateMCPTool").(func(context.Context, *models.MCPTool) error)
	mustOn("OnCreateMCPTool", fn)
	return fn(ctx, in)
}

func (s *Store) RetrieveMCPTool(ctx context.Context, id ulid.ULID) (*models.MCPTool, error) {
	s.incCall("RetrieveMCPTool")
	fn, _ := s.takeOn("OnRetrieveMCPTool").(func(context.Context, ulid.ULID) (*models.MCPTool, error))
	mustOn("OnRetrieveMCPTool", fn)
	return fn(ctx, id)
}

func (s *Store) UpdateMCPTool(ctx context.Context, in *models.MCPTool) error {
	s.incCall("UpdateMCPTool")
	fn, _ := s.takeOn("OnUpdateMCPTool").(func(context.Context, *models.MCPTool) error)
	mustOn("OnUpdateMCPTool", fn)
	return fn(ctx, in)
}

func (s *Store) DeleteMCPTool(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteMCPTool")
	fn, _ := s.takeOn("OnDeleteMCPTool").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteMCPTool", fn)
	return fn(ctx, id)
}
