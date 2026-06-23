package store

// Implements store and transaction operations for the TestCase model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var testCases *tidal.CRUD[*models.TestCase] = tidal.New[*models.TestCase]("test_cases")

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListTestCases(filter filter.ListFilter) (tidal.Cursor[*models.TestCase], error) {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.ListTestCases(filter)
	}
	return testCases.List(tx.Tx, filter)
}

func (tx *Txn) CreateTestCase(testCase *models.TestCase) (sql.Result, error) {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.CreateTestCase(testCase)
	}
	return testCases.Create(tx.Tx, testCase)
}

func (tx *Txn) RetrieveTestCase(id ulid.ULID) (*models.TestCase, error) {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.RetrieveTestCase(id)
	}
	return testCases.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateTestCase(testCase *models.TestCase) error {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.UpdateTestCase(testCase)
	}
	return testCases.Update(tx.Tx, testCase)
}

func (tx *Txn) DeleteTestCase(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.DeleteTestCase(id)
	}
	return testCases.Delete(tx.Tx, sql.Named("id", id))
}

// TODO: implement CreateCompassTestCases when storev2 backs the Compass API.
// Compass POST /compass/testcases/batch groups test cases by task_id, validates
// agent ownership, and creates rows in one transaction. See pkg/store/postgres/testcases.go
// and pkg/server/compass.go for v1 behavior.

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListTestCases(ctx context.Context, filter filter.ListFilter) (out []*models.TestCase, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.TestCase]
		if cursor, terr = tx.ListTestCases(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateTestCase(ctx context.Context, testCase *models.TestCase) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateTestCase(testCase)
		return err
	})
}

func (s *Store) RetrieveTestCase(ctx context.Context, id ulid.ULID) (testCase *models.TestCase, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		testCase, terr = tx.RetrieveTestCase(id)
		return terr
	})
	return testCase, err
}

func (s *Store) UpdateTestCase(ctx context.Context, testCase *models.TestCase) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateTestCase(testCase)
	})
}

func (s *Store) DeleteTestCase(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteTestCase(id)
		return err
	})
}
