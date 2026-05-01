package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// LLM Transaction methods
//===========================================================================

func (t *Tx) ListLLMs(page *models.ULIDCursor) (*models.LLMPage, error) {
	t.incCall("ListLLMs")
	mustOn("OnListLLMs", t.OnListLLMs)
	return t.OnListLLMs(page)
}

func (t *Tx) CreateLLM(in *models.LLM) error {
	t.incCall("CreateLLM")
	mustOn("OnCreateLLM", t.OnCreateLLM)
	return t.OnCreateLLM(in)
}

func (t *Tx) RetrieveLLM(id any) (*models.LLM, error) {
	t.incCall("RetrieveLLM")
	mustOn("OnRetrieveLLM", t.OnRetrieveLLM)
	return t.OnRetrieveLLM(id)
}

func (t *Tx) UpdateLLM(in *models.LLM) error {
	t.incCall("UpdateLLM")
	mustOn("OnUpdateLLM", t.OnUpdateLLM)
	return t.OnUpdateLLM(in)
}

func (t *Tx) DeleteLLM(id ulid.ULID) error {
	t.incCall("DeleteLLM")
	mustOn("OnDeleteLLM", t.OnDeleteLLM)
	return t.OnDeleteLLM(id)
}

//===========================================================================
// LLM Store methods
//===========================================================================

func (s *Store) ListLLMs(ctx context.Context, page *models.ULIDCursor) (*models.LLMPage, error) {
	s.incCall("ListLLMs")
	fn, _ := s.takeOn("OnListLLMs").(func(context.Context, *models.ULIDCursor) (*models.LLMPage, error))
	mustOn("OnListLLMs", fn)
	return fn(ctx, page)
}

func (s *Store) CreateLLM(ctx context.Context, in *models.LLM) error {
	s.incCall("CreateLLM")
	fn, _ := s.takeOn("OnCreateLLM").(func(context.Context, *models.LLM) error)
	mustOn("OnCreateLLM", fn)
	return fn(ctx, in)
}

func (s *Store) RetrieveLLM(ctx context.Context, id any) (*models.LLM, error) {
	s.incCall("RetrieveLLM")
	fn, _ := s.takeOn("OnRetrieveLLM").(func(context.Context, any) (*models.LLM, error))
	mustOn("OnRetrieveLLM", fn)
	return fn(ctx, id)
}

func (s *Store) UpdateLLM(ctx context.Context, in *models.LLM) error {
	s.incCall("UpdateLLM")
	fn, _ := s.takeOn("OnUpdateLLM").(func(context.Context, *models.LLM) error)
	mustOn("OnUpdateLLM", fn)
	return fn(ctx, in)
}

func (s *Store) DeleteLLM(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteLLM")
	fn, _ := s.takeOn("OnDeleteLLM").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteLLM", fn)
	return fn(ctx, id)
}
