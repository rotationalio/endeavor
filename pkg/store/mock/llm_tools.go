package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// LLM Tool Transaction Methods
//===========================================================================

func (t *Tx) ListLLMTools(*models.ULIDCursor) (*models.LLMToolPage, error) {
	return nil, nil
}

func (t *Tx) CreateLLMTool(*models.LLMTool) error {
	return nil
}

func (t *Tx) RetrieveLLMTool(any) (*models.LLMTool, error) {
	return nil, nil
}

func (t *Tx) UpdateLLMTool(*models.LLMTool) error {
	return nil
}

func (t *Tx) DeleteLLMTool(ulid.ULID) error {
	return nil
}

//===========================================================================
// LLM Tool Store Methods
//===========================================================================

func (s *Store) ListLLMTools(context.Context, *models.ULIDCursor) (*models.LLMToolPage, error) {
	return nil, nil
}

func (s *Store) CreateLLMTool(context.Context, *models.LLMTool) error {
	return nil
}

func (s *Store) RetrieveLLMTool(ctx context.Context, identifier any) (out *models.LLMTool, err error) {
	return nil, nil
}

func (s *Store) UpdateLLMTool(context.Context, *models.LLMTool) error {
	return nil
}

func (s *Store) DeleteLLMTool(context.Context, ulid.ULID) error {
	return nil
}
