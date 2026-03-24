//go:build honu

package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// LLM Transaction methods
//===========================================================================

func (t *Tx) ListLLMs(*models.ULIDCursor) (*models.LLMPage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateLLM(*models.LLM) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveLLM(any) (*models.LLM, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateLLM(*models.LLM) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteLLM(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// LLM Store methods
//===========================================================================

func (s *Store) ListLLMs(context.Context, *models.ULIDCursor) (*models.LLMPage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateLLM(context.Context, *models.LLM) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveLLM(context.Context, any) (*models.LLM, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateLLM(context.Context, *models.LLM) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteLLM(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
