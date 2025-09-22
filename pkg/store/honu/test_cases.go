package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

func (t *Transaction) CreateTestCase(ctx context.Context, in *models.TestCase) (err error) {
	return nil
}

func (s *Store) CreateTestCase(ctx context.Context, in *models.TestCase) (err error) {
	return nil
}

func (t *Transaction) GetTestCase(ctx context.Context, id ulid.ULID) (out *models.TestCase, err error) {
	return nil, nil
}

func (s *Store) GetTestCase(ctx context.Context, id ulid.ULID) (out *models.TestCase, err error) {
	return nil, nil
}

func (t *Transaction) ListTestCases(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.TestCasePage, err error) {
	return nil, nil
}

func (s *Store) ListTestCases(ctx context.Context, id ulid.ULID, page *models.ULIDCursor) (out *models.TestCasePage, err error) {
	return nil, nil
}

func (t *Transaction) UpdateTestCase(ctx context.Context, in *models.TestCase) (err error) {
	return nil
}

func (s *Store) UpdateTestCase(ctx context.Context, in *models.TestCase) (err error) {
	return nil
}

func (t *Transaction) DeleteTestCase(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}

func (s *Store) DeleteTestCase(ctx context.Context, id ulid.ULID) (err error) {
	return nil
}
