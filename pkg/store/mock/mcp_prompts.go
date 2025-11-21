package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCP Prompt Transaction Methods
//===========================================================================

func (t *Tx) ListMCPPrompts(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPPromptPage, error) {
	return nil, nil
}

func (t *Tx) CreateMCPPrompt(*models.MCPPrompt) error {
	return nil
}

func (t *Tx) RetrieveMCPPrompt(ulid.ULID) (*models.MCPPrompt, error) {
	return nil, nil
}

func (t *Tx) UpdateMCPPrompt(*models.MCPPrompt) error {
	return nil
}

func (t *Tx) DeleteMCPPrompt(ulid.ULID) error {
	return nil
}

//===========================================================================
// MCP Prompt Store Methods
//===========================================================================

func (s *Store) ListMCPPrompts(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPPromptPage, error) {
	return nil, nil
}

func (s *Store) CreateMCPPrompt(context.Context, *models.MCPPrompt) error {
	return nil
}

func (s *Store) RetrieveMCPPrompt(context.Context, ulid.ULID) (*models.MCPPrompt, error) {
	return nil, nil
}

func (s *Store) UpdateMCPPrompt(context.Context, *models.MCPPrompt) error {
	return nil
}

func (s *Store) DeleteMCPPrompt(context.Context, ulid.ULID) error {
	return nil
}
