package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCPTool Transaction methods
//===========================================================================

func (t *Tx) ListMCPTools(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPToolPage, error) {
	mustOn("OnListMCPTools", t.OnListMCPTools)
	return t.OnListMCPTools(integrationID, page)
}

func (t *Tx) CreateMCPTool(in *models.MCPTool) error {
	mustOn("OnCreateMCPTool", t.OnCreateMCPTool)
	return t.OnCreateMCPTool(in)
}

func (t *Tx) RetrieveMCPTool(id ulid.ULID) (*models.MCPTool, error) {
	mustOn("OnRetrieveMCPTool", t.OnRetrieveMCPTool)
	return t.OnRetrieveMCPTool(id)
}

func (t *Tx) UpdateMCPTool(in *models.MCPTool) error {
	mustOn("OnUpdateMCPTool", t.OnUpdateMCPTool)
	return t.OnUpdateMCPTool(in)
}

func (t *Tx) DeleteMCPTool(id ulid.ULID) error {
	mustOn("OnDeleteMCPTool", t.OnDeleteMCPTool)
	return t.OnDeleteMCPTool(id)
}

//===========================================================================
// MCPTool Store methods
//===========================================================================

func (s *Store) ListMCPTools(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPToolPage, error) {
	mustOn("OnListMCPTools", s.OnListMCPTools)
	return s.OnListMCPTools(ctx, integrationID, page)
}

func (s *Store) CreateMCPTool(ctx context.Context, in *models.MCPTool) error {
	mustOn("OnCreateMCPTool", s.OnCreateMCPTool)
	return s.OnCreateMCPTool(ctx, in)
}

func (s *Store) RetrieveMCPTool(ctx context.Context, id ulid.ULID) (*models.MCPTool, error) {
	mustOn("OnRetrieveMCPTool", s.OnRetrieveMCPTool)
	return s.OnRetrieveMCPTool(ctx, id)
}

func (s *Store) UpdateMCPTool(ctx context.Context, in *models.MCPTool) error {
	mustOn("OnUpdateMCPTool", s.OnUpdateMCPTool)
	return s.OnUpdateMCPTool(ctx, in)
}

func (s *Store) DeleteMCPTool(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteMCPTool", s.OnDeleteMCPTool)
	return s.OnDeleteMCPTool(ctx, id)
}
