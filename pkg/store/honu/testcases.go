//go:build honu

package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// TestCases Transaction methods
//===========================================================================

func (t *Tx) ListTestCases(taskID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) CreateTestCase(*models.TestCase) error {
	return errors.ErrNotImplemented
}

func (t *Tx) RetrieveTestCase(ulid.ULID) (*models.TestCase, error) {
	return nil, errors.ErrNotImplemented
}

func (t *Tx) UpdateTestCase(*models.TestCase) error {
	return errors.ErrNotImplemented
}

func (t *Tx) DeleteTestCase(ulid.ULID) error {
	return errors.ErrNotImplemented
}

//===========================================================================
// TestCases Store methods
//===========================================================================

func (s *Store) ListTestCases(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) CreateTestCase(context.Context, *models.TestCase) error {
	return errors.ErrNotImplemented
}

func (s *Store) RetrieveTestCase(context.Context, ulid.ULID) (*models.TestCase, error) {
	return nil, errors.ErrNotImplemented
}

func (s *Store) UpdateTestCase(context.Context, *models.TestCase) error {
	return errors.ErrNotImplemented
}

func (s *Store) DeleteTestCase(context.Context, ulid.ULID) error {
	return errors.ErrNotImplemented
}
