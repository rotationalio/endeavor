package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// TestCases Transaction methods
//===========================================================================

func (t *Tx) ListTestCases(taskID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error) {
	return nil, nil
}

func (t *Tx) CreateTestCase(*models.TestCase) error {
	return nil
}

func (t *Tx) RetrieveTestCase(ulid.ULID) (*models.TestCase, error) {
	return nil, nil
}

func (t *Tx) UpdateTestCase(*models.TestCase) error {
	return nil
}

func (t *Tx) DeleteTestCase(ulid.ULID) error {
	return nil
}

//===========================================================================
// TestCases Store methods
//===========================================================================

func (s *Store) ListTestCases(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error) {
	return nil, nil
}

func (s *Store) CreateTestCase(context.Context, *models.TestCase) error {
	return nil
}

func (s *Store) CreateCompassTestCases(context.Context, []*models.TestCase) ([]*models.TestCase, error) {
	return nil, nil
}

func (s *Store) RetrieveTestCase(context.Context, ulid.ULID) (*models.TestCase, error) {
	return nil, nil
}

func (s *Store) UpdateTestCase(context.Context, *models.TestCase) error {
	return nil
}

func (s *Store) DeleteTestCase(context.Context, ulid.ULID) error {
	return nil
}
