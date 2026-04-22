package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// TestCase Transaction methods
//===========================================================================

func (t *Tx) ListTestCases(taskID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error) {
	mustOn("OnListTestCases", t.OnListTestCases)
	return t.OnListTestCases(taskID, page)
}

func (t *Tx) CreateTestCase(in *models.TestCase) error {
	mustOn("OnCreateTestCase", t.OnCreateTestCase)
	return t.OnCreateTestCase(in)
}

func (t *Tx) RetrieveTestCase(id ulid.ULID) (*models.TestCase, error) {
	mustOn("OnRetrieveTestCase", t.OnRetrieveTestCase)
	return t.OnRetrieveTestCase(id)
}

func (t *Tx) UpdateTestCase(in *models.TestCase) error {
	mustOn("OnUpdateTestCase", t.OnUpdateTestCase)
	return t.OnUpdateTestCase(in)
}

func (t *Tx) DeleteTestCase(id ulid.ULID) error {
	mustOn("OnDeleteTestCase", t.OnDeleteTestCase)
	return t.OnDeleteTestCase(id)
}

//===========================================================================
// TestCase Store methods
//===========================================================================

func (s *Store) ListTestCases(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error) {
	mustOn("OnListTestCases", s.OnListTestCases)
	return s.OnListTestCases(ctx, taskID, page)
}

func (s *Store) CreateTestCase(ctx context.Context, in *models.TestCase) error {
	mustOn("OnCreateTestCase", s.OnCreateTestCase)
	return s.OnCreateTestCase(ctx, in)
}

func (s *Store) CreateCompassTestCases(ctx context.Context, in []*models.TestCase) ([]*models.TestCase, error) {
	mustOn("OnCreateCompassTestCases", s.OnCreateCompassTestCases)
	return s.OnCreateCompassTestCases(ctx, in)
}

func (s *Store) RetrieveTestCase(ctx context.Context, id ulid.ULID) (*models.TestCase, error) {
	mustOn("OnRetrieveTestCase", s.OnRetrieveTestCase)
	return s.OnRetrieveTestCase(ctx, id)
}

func (s *Store) UpdateTestCase(ctx context.Context, in *models.TestCase) error {
	mustOn("OnUpdateTestCase", s.OnUpdateTestCase)
	return s.OnUpdateTestCase(ctx, in)
}

func (s *Store) DeleteTestCase(ctx context.Context, id ulid.ULID) error {
	mustOn("OnDeleteTestCase", s.OnDeleteTestCase)
	return s.OnDeleteTestCase(ctx, id)
}
