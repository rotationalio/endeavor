package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (t *Transaction) CreateLLM(ctx context.Context, in *models.LLM) (err error) {
	return nil
}

func (s *Store) CreateLLM(ctx context.Context, in *models.LLM) (err error) {
	return nil
}

func (t *Transaction) GetLLM(ctx context.Context, id ulid.ULID) (out *models.LLM, err error) {
	return nil, nil
}

func (s *Store) GetLLM(ctx context.Context, id ulid.ULID) (out *models.LLM, err error) {
	return nil, nil
}

func (t *Transaction) ListLLMs(ctx context.Context, page *models.ULIDCursor) (out *models.LLMPage, err error) {
	return nil, nil
}

func (s *Store) ListLLMs(ctx context.Context, page *models.ULIDCursor) (out *models.LLMPage, err error) {
	return nil, nil
}

func (t *Transaction) UpdateLLM(ctx context.Context, in *models.LLM) (err error) {
	return nil
}

func (s *Store) UpdateLLM(ctx context.Context, in *models.LLM) (err error) {
	return nil
}

func (t *Transaction) DeleteLLM(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}

func (s *Store) DeleteLLM(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}
