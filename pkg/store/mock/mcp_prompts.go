package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCPPrompt Transaction methods
//===========================================================================

func (t *Tx) ListMCPPrompts(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPPromptPage, error) {
	mustOn("OnListMCPPrompts", t.OnListMCPPrompts)
	return t.OnListMCPPrompts(integrationID, page)
}

func (t *Tx) CreateMCPPrompt(in *models.MCPPrompt) error {
	mustOn("OnCreateMCPPrompt", t.OnCreateMCPPrompt)
	return t.OnCreateMCPPrompt(in)
}

func (t *Tx) RetrieveMCPPrompt(id ulid.ULID) (*models.MCPPrompt, error) {
	mustOn("OnRetrieveMCPPrompt", t.OnRetrieveMCPPrompt)
	return t.OnRetrieveMCPPrompt(id)
}

func (t *Tx) UpdateMCPPrompt(in *models.MCPPrompt) error {
	mustOn("OnUpdateMCPPrompt", t.OnUpdateMCPPrompt)
	return t.OnUpdateMCPPrompt(in)
}

func (t *Tx) DeleteMCPPrompt(id ulid.ULID) error {
	mustOn("OnDeleteMCPPrompt", t.OnDeleteMCPPrompt)
	return t.OnDeleteMCPPrompt(id)
}

//===========================================================================
// MCPPrompt Store methods
//===========================================================================

func (s *Store) ListMCPPrompts(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPPromptPage, error) {
	mustOn("OnListMCPPrompts", s.OnListMCPPrompts)
	return s.OnListMCPPrompts(ctx, integrationID, page)
}

func (s *Store) CreateMCPPrompt(ctx context.Context, in *models.MCPPrompt) error {
	mustOn("OnCreateMCPPrompt", s.OnCreateMCPPrompt)
	return s.OnCreateMCPPrompt(ctx, in)
}

func (s *Store) RetrieveMCPPrompt(ctx context.Context, id ulid.ULID) (*models.MCPPrompt, error) {
	mustOn("OnRetrieveMCPPrompt", s.OnRetrieveMCPPrompt)
	return s.OnRetrieveMCPPrompt(ctx, id)
}

func (s *Store) UpdateMCPPrompt(ctx context.Context, in *models.MCPPrompt) error {
	mustOn("OnUpdateMCPPrompt", s.OnUpdateMCPPrompt)
	return s.OnUpdateMCPPrompt(ctx, in)
}

func (s *Store) DeleteMCPPrompt(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteMCPPrompt", s.OnDeleteMCPPrompt)
	return s.OnDeleteMCPPrompt(ctx, id)
}
