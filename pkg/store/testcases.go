package store

// Implements store and transaction operations for the TestCase model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListTestCases(filter filter.ListFilter) (tidal.Cursor[*models.TestCase], error) {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.ListTestCases(filter)
	}
	return crud.TestCases.List(tx.Tx, filter)
}

func (tx *Txn) CreateTestCase(testCase *models.TestCase) (sql.Result, error) {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.CreateTestCase(testCase)
	}
	return crud.TestCases.Create(tx.Tx, testCase)
}

func (tx *Txn) RetrieveTestCase(id ulid.ULID) (*models.TestCase, error) {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.RetrieveTestCase(id)
	}
	return crud.TestCases.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateTestCase(testCase *models.TestCase) error {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.UpdateTestCase(testCase)
	}
	return crud.TestCases.Update(tx.Tx, testCase)
}

func (tx *Txn) DeleteTestCase(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.DeleteTestCase(id)
	}
	return crud.TestCases.Delete(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) CreateCompassTestCase(taskID ulid.ULID, testCase *models.TestCase, testCaseVersion *models.TestCaseVersion) (err error) {
	if b, ok := tx.Tx.(TestCaseStore); ok {
		return b.CreateCompassTestCase(taskID, testCase, testCaseVersion)
	}

	if _, err = tx.CreateTestCase(testCase); err != nil {
		return err
	}

	// Associate the test case version with the test case.
	testCaseVersion.TestCaseID = testCase.ID
	if _, err = tx.CreateTestCaseVersion(testCaseVersion); err != nil {
		return err
	}

	// TODO: Handle attachments on the version.

	// Handle associations
	if !taskID.IsZero() {
		if _, err = tx.CreateTaskTestCase(&models.TaskTestCase{
			TaskID:     taskID,
			TestCaseID: testCase.ID,
		}); err != nil {
			return err
		}
	}
	return nil
}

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

func (s *Store) CreateCompassTestCase(ctx context.Context, taskID ulid.ULID, testCase *models.TestCase, testCaseVersion *models.TestCaseVersion) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.CreateCompassTestCase(taskID, testCase, testCaseVersion)
	})
}
