package store

// Implements store and transaction operations for the TestCaseVersion model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var testCaseVersions *tidal.CRUD[*models.TestCaseVersion] = tidal.New[*models.TestCaseVersion]("test_case_versions")

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListTestCaseVersions(filter filter.ListFilter) (tidal.Cursor[*models.TestCaseVersion], error) {
	if b, ok := tx.Tx.(TestCaseVersionStore); ok {
		return b.ListTestCaseVersions(filter)
	}
	return testCaseVersions.List(tx.Tx, filter)
}

func (tx *Txn) CreateTestCaseVersion(version *models.TestCaseVersion) (sql.Result, error) {
	if b, ok := tx.Tx.(TestCaseVersionStore); ok {
		return b.CreateTestCaseVersion(version)
	}
	return testCaseVersions.Create(tx.Tx, version)
}

func (tx *Txn) RetrieveTestCaseVersion(id ulid.ULID) (*models.TestCaseVersion, error) {
	if b, ok := tx.Tx.(TestCaseVersionStore); ok {
		return b.RetrieveTestCaseVersion(id)
	}
	return testCaseVersions.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateTestCaseVersion(version *models.TestCaseVersion) error {
	if b, ok := tx.Tx.(TestCaseVersionStore); ok {
		return b.UpdateTestCaseVersion(version)
	}
	return testCaseVersions.Update(tx.Tx, version)
}

func (tx *Txn) DeleteTestCaseVersion(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(TestCaseVersionStore); ok {
		return b.DeleteTestCaseVersion(id)
	}
	return testCaseVersions.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListTestCaseVersions(ctx context.Context, filter filter.ListFilter) (out []*models.TestCaseVersion, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.TestCaseVersion]
		if cursor, terr = tx.ListTestCaseVersions(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateTestCaseVersion(ctx context.Context, version *models.TestCaseVersion) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateTestCaseVersion(version)
		return err
	})
}

func (s *Store) RetrieveTestCaseVersion(ctx context.Context, id ulid.ULID) (version *models.TestCaseVersion, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		version, terr = tx.RetrieveTestCaseVersion(id)
		return terr
	})
	return version, err
}

func (s *Store) UpdateTestCaseVersion(ctx context.Context, version *models.TestCaseVersion) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateTestCaseVersion(version)
	})
}

func (s *Store) DeleteTestCaseVersion(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteTestCaseVersion(id)
		return err
	})
}
