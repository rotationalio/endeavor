package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// TestCase Transaction methods
//===========================================================================

func (t *Tx) ListTestCases(taskID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error) {
	t.incCall("ListTestCases")
	mustOn("OnListTestCases", t.OnListTestCases)
	return t.OnListTestCases(taskID, page)
}

func (t *Tx) CreateTestCase(in *models.TestCase) error {
	t.incCall("CreateTestCase")
	mustOn("OnCreateTestCase", t.OnCreateTestCase)
	return t.OnCreateTestCase(in)
}

func (t *Tx) RetrieveTestCase(id ulid.ULID) (*models.TestCase, error) {
	t.incCall("RetrieveTestCase")
	mustOn("OnRetrieveTestCase", t.OnRetrieveTestCase)
	return t.OnRetrieveTestCase(id)
}

func (t *Tx) UpdateTestCase(in *models.TestCase) error {
	t.incCall("UpdateTestCase")
	mustOn("OnUpdateTestCase", t.OnUpdateTestCase)
	return t.OnUpdateTestCase(in)
}

func (t *Tx) DeleteTestCase(id ulid.ULID) error {
	t.incCall("DeleteTestCase")
	mustOn("OnDeleteTestCase", t.OnDeleteTestCase)
	return t.OnDeleteTestCase(id)
}

//===========================================================================
// TestCase Store methods
//===========================================================================

func (s *Store) ListTestCases(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error) {
	s.incCall("ListTestCases")
	fn, _ := s.takeOn("OnListTestCases").(func(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (*models.TestCasePage, error))
	mustOn("OnListTestCases", fn)
	return fn(ctx, taskID, page)
}

func (s *Store) CreateTestCase(ctx context.Context, in *models.TestCase) error {
	s.incCall("CreateTestCase")
	fn, _ := s.takeOn("OnCreateTestCase").(func(context.Context, *models.TestCase) error)
	mustOn("OnCreateTestCase", fn)
	return fn(ctx, in)
}

func (s *Store) CreateCompassTestCases(ctx context.Context, in []*models.TestCase) ([]*models.TestCase, error) {
	s.incCall("CreateCompassTestCases")
	fn, _ := s.takeOn("OnCreateCompassTestCases").(func(context.Context, []*models.TestCase) ([]*models.TestCase, error))
	mustOn("OnCreateCompassTestCases", fn)
	return fn(ctx, in)
}

func (s *Store) RetrieveTestCase(ctx context.Context, id ulid.ULID) (*models.TestCase, error) {
	s.incCall("RetrieveTestCase")
	fn, _ := s.takeOn("OnRetrieveTestCase").(func(context.Context, ulid.ULID) (*models.TestCase, error))
	mustOn("OnRetrieveTestCase", fn)
	return fn(ctx, id)
}

func (s *Store) UpdateTestCase(ctx context.Context, in *models.TestCase) error {
	s.incCall("UpdateTestCase")
	fn, _ := s.takeOn("OnUpdateTestCase").(func(context.Context, *models.TestCase) error)
	mustOn("OnUpdateTestCase", fn)
	return fn(ctx, in)
}

func (s *Store) DeleteTestCase(ctx context.Context, id ulid.ULID) error {
	s.incCall("DeleteTestCase")
	fn, _ := s.takeOn("OnDeleteTestCase").(func(context.Context, ulid.ULID) error)
	mustOn("OnDeleteTestCase", fn)
	return fn(ctx, id)
}
