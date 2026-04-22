package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// LLM Transaction methods
//===========================================================================

func (t *Tx) ListLLMs(page *models.ULIDCursor) (*models.LLMPage, error) {
	mustOn("OnListLLMs", t.OnListLLMs)
	return t.OnListLLMs(page)
}

func (t *Tx) CreateLLM(in *models.LLM) error {
	mustOn("OnCreateLLM", t.OnCreateLLM)
	return t.OnCreateLLM(in)
}

func (t *Tx) RetrieveLLM(id any) (*models.LLM, error) {
	mustOn("OnRetrieveLLM", t.OnRetrieveLLM)
	return t.OnRetrieveLLM(id)
}

func (t *Tx) UpdateLLM(in *models.LLM) error {
	mustOn("OnUpdateLLM", t.OnUpdateLLM)
	return t.OnUpdateLLM(in)
}

func (t *Tx) DeleteLLM(id ulid.ULID) error {
	mustOn("OnDeleteLLM", t.OnDeleteLLM)
	return t.OnDeleteLLM(id)
}

//===========================================================================
// LLM Store methods
//===========================================================================

func (s *Store) ListLLMs(ctx context.Context, page *models.ULIDCursor) (*models.LLMPage, error) {
	mustOn("OnListLLMs", s.OnListLLMs)
	return s.OnListLLMs(ctx, page)
}

func (s *Store) CreateLLM(ctx context.Context, in *models.LLM) error {
	mustOn("OnCreateLLM", s.OnCreateLLM)
	return s.OnCreateLLM(ctx, in)
}

func (s *Store) RetrieveLLM(ctx context.Context, id any) (*models.LLM, error) {
	mustOn("OnRetrieveLLM", s.OnRetrieveLLM)
	return s.OnRetrieveLLM(ctx, id)
}

func (s *Store) UpdateLLM(ctx context.Context, in *models.LLM) error {
	mustOn("OnUpdateLLM", s.OnUpdateLLM)
	return s.OnUpdateLLM(ctx, in)
}

func (s *Store) DeleteLLM(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteLLM", s.OnDeleteLLM)
	return s.OnDeleteLLM(ctx, id)
}
