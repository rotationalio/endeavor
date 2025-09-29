package postgres

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// LLM Transaction methods
//===========================================================================

func (t *Tx) ListLLMs(*models.ULIDCursor) (*models.LLMPage, error) {
	return nil, nil
}

func (t *Tx) CreateLLM(*models.LLM) error {
	return nil
}

func (t *Tx) RetrieveLLM(any) (*models.LLM, error) {
	return nil, nil
}

func (t *Tx) UpdateLLM(*models.LLM) error {
	return nil
}

func (t *Tx) DeleteLLM(ulid.ULID) error {
	return nil
}

//===========================================================================
// LLM Store methods
//===========================================================================

func (s *Store) ListLLMs(context.Context, *models.ULIDCursor) (*models.LLMPage, error) {
	return nil, nil
}

func (s *Store) CreateLLM(context.Context, *models.LLM) error {
	return nil
}

func (s *Store) RetrieveLLM(context.Context, any) (*models.LLM, error) {
	return nil, nil
}

func (s *Store) UpdateLLM(context.Context, *models.LLM) error {
	return nil
}

func (s *Store) DeleteLLM(context.Context, ulid.ULID) error {
	return nil
}
