package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCPPrompt Transaction methods
//===========================================================================

func (t *Tx) ListMCPPrompts(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPPromptPage, error) {
	t.incCall("ListMCPPrompts")
	mustOn("OnListMCPPrompts", t.OnListMCPPrompts)
	return t.OnListMCPPrompts(integrationID, page)
}

func (t *Tx) CreateMCPPrompt(in *models.MCPPrompt) error {
	t.incCall("CreateMCPPrompt")
	mustOn("OnCreateMCPPrompt", t.OnCreateMCPPrompt)
	return t.OnCreateMCPPrompt(in)
}

func (t *Tx) RetrieveMCPPrompt(id ulid.ULID) (*models.MCPPrompt, error) {
	t.incCall("RetrieveMCPPrompt")
	mustOn("OnRetrieveMCPPrompt", t.OnRetrieveMCPPrompt)
	return t.OnRetrieveMCPPrompt(id)
}

func (t *Tx) UpdateMCPPrompt(in *models.MCPPrompt) error {
	t.incCall("UpdateMCPPrompt")
	mustOn("OnUpdateMCPPrompt", t.OnUpdateMCPPrompt)
	return t.OnUpdateMCPPrompt(in)
}

func (t *Tx) DeleteMCPPrompt(id ulid.ULID) error {
	t.incCall("DeleteMCPPrompt")
	mustOn("OnDeleteMCPPrompt", t.OnDeleteMCPPrompt)
	return t.OnDeleteMCPPrompt(id)
}

//===========================================================================
// MCPPrompt Store methods
//===========================================================================

func (s *Store) ListMCPPrompts(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPPromptPage, error) {
	s.incCall("ListMCPPrompts")
	fn, _ := s.takeOn("OnListMCPPrompts").(func(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPPromptPage, error))
	mustOn("OnListMCPPrompts", fn)
	return fn(ctx, integrationID, page)
}

func (s *Store) CreateMCPPrompt(ctx context.Context, in *models.MCPPrompt) error {
	s.incCall("CreateMCPPrompt")
	fn, _ := s.takeOn("OnCreateMCPPrompt").(func(context.Context, *models.MCPPrompt) error)
	mustOn("OnCreateMCPPrompt", fn)
	return fn(ctx, in)
}

func (s *Store) RetrieveMCPPrompt(ctx context.Context, id ulid.ULID) (*models.MCPPrompt, error) {
	s.incCall("RetrieveMCPPrompt")
	fn, _ := s.takeOn("OnRetrieveMCPPrompt").(func(context.Context, ulid.ULID) (*models.MCPPrompt, error))
	mustOn("OnRetrieveMCPPrompt", fn)
	return fn(ctx, id)
}

func (s *Store) UpdateMCPPrompt(ctx context.Context, in *models.MCPPrompt) error {
	s.incCall("UpdateMCPPrompt")
	fn, _ := s.takeOn("OnUpdateMCPPrompt").(func(context.Context, *models.MCPPrompt) error)
	mustOn("OnUpdateMCPPrompt", fn)
	return fn(ctx, in)
}

func (s *Store) DeleteMCPPrompt(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteMCPPrompt")
	fn, _ := s.takeOn("OnDeleteMCPPrompt").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteMCPPrompt", fn)
	return fn(ctx, id)
}
