//go:build honu

package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCP Prompt Transaction Methods
//===========================================================================

func (t *Tx) ListMCPPrompts(integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPPromptPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateMCPPrompt(*models.MCPPrompt) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveMCPPrompt(ulid.ULID) (*models.MCPPrompt, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateMCPPrompt(*models.MCPPrompt) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteMCPPrompt(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// MCP Prompt Store Methods
//===========================================================================

func (s *Store) ListMCPPrompts(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (*models.MCPPromptPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateMCPPrompt(context.Context, *models.MCPPrompt) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveMCPPrompt(context.Context, ulid.ULID) (*models.MCPPrompt, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateMCPPrompt(context.Context, *models.MCPPrompt) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteMCPPrompt(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
