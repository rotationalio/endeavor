package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// LLM Tool Transaction Methods
//===========================================================================

func (t *Tx) ListLLMTools(*models.ULIDCursor) (*models.LLMToolPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateLLMTool(*models.LLMTool) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveLLMTool(any) (*models.LLMTool, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateLLMTool(*models.LLMTool) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteLLMTool(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// LLM Tool Store Methods
//===========================================================================

func (s *Store) ListLLMTools(context.Context, *models.ULIDCursor) (*models.LLMToolPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateLLMTool(context.Context, *models.LLMTool) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveLLMTool(context.Context, any) (*models.LLMTool, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateLLMTool(context.Context, *models.LLMTool) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteLLMTool(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
