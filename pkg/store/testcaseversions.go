package store

// Implements store and transaction operations for the TestCaseVersion model.

import (
	"context"
	"database/sql"
	"fmt"

	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/tidal/store"
	"go.rtnl.ai/ulid"
)

var (
	testCaseVersionAttachmentsSQL = fmt.Sprintf(
		`SELECT %s FROM test_case_attachments tca
			JOIN media m ON m.id=tca.media_id
		WHERE tca.test_case_version_id=:id
		ORDER BY m.id`,
		store.FieldList("m", crud.Media.Fields(tidal.List)),
	)
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListTestCaseVersions(filter filter.ListFilter) (tidal.Cursor[*models.TestCaseVersion], error) {
	if b, ok := tx.Tx.(TestCaseVersionStore); ok {
		return b.ListTestCaseVersions(filter)
	}
	return crud.TestCaseVersions.List(tx.Tx, filter)
}

func (tx *Txn) CreateTestCaseVersion(version *models.TestCaseVersion) (sql.Result, error) {
	if b, ok := tx.Tx.(TestCaseVersionStore); ok {
		return b.CreateTestCaseVersion(version)
	}
	return crud.TestCaseVersions.Create(tx.Tx, version)
}

func (tx *Txn) RetrieveLatestTestCaseVersion(testcaseID ulid.ULID) (out *models.TestCaseVersion, err error) {
	if b, ok := tx.Tx.(TestCaseVersionStore); ok {
		return b.RetrieveLatestTestCaseVersion(testcaseID)
	}

	var cursor tidal.Cursor[*models.TestCaseVersion]
	// A version number alone cannot tell us whether an older record exists.
	if cursor, err = tx.ListTestCaseVersions(filter.Where("test_case_id", filter.Eq, testcaseID).OrderBy("-version").Limit(2)); err != nil {
		return nil, err
	}
	defer cursor.CloseRows()

	var rows []*models.TestCaseVersion
	if rows, err = cursor.List(); err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, tidal.ErrNotFound
	}

	if out, err = tx.RetrieveTestCaseVersion(rows[0].ID); err != nil {
		return nil, err
	}
	out.HasOlderVersions = len(rows) > 1
	return out, nil
}

func (tx *Txn) RetrieveVersionForTestCase(testcaseID ulid.ULID, version int) (out *models.TestCaseVersion, err error) {
	if b, ok := tx.Tx.(TestCaseVersionStore); ok {
		return b.RetrieveVersionForTestCase(testcaseID, version)
	}

	var cursor tidal.Cursor[*models.TestCaseVersion]
	if cursor, err = tx.ListTestCaseVersions(filter.Where("test_case_id", filter.Eq, testcaseID).And("version", filter.Eq, version).Limit(1)); err != nil {
		return nil, err
	}
	defer cursor.CloseRows()

	var rows []*models.TestCaseVersion
	if rows, err = cursor.List(); err != nil {
		return nil, err
	}
	if len(rows) != 1 {
		return nil, tidal.ErrNotFound
	}

	return tx.RetrieveTestCaseVersion(rows[0].ID)
}

func (tx *Txn) RetrieveTestCaseVersion(id ulid.ULID) (out *models.TestCaseVersion, err error) {
	if b, ok := tx.Tx.(TestCaseVersionStore); ok {
		return b.RetrieveTestCaseVersion(id)
	}
	if out, err = crud.TestCaseVersions.Retrieve(tx.Tx, sql.Named("id", id)); err != nil {
		return nil, err
	}

	if out.Attachments, err = tx.RetrieveTestCaseVersionAttachments(id); err != nil {
		return nil, err
	}
	return out, nil
}

func (tx *Txn) RetrieveTestCaseVersionAttachments(id ulid.ULID) (out []*models.Media, err error) {
	var rows *sql.Rows
	if rows, err = tx.Query(testCaseVersionAttachmentsSQL, sql.Named("id", id)); err != nil {
		return nil, err
	}

	cursor := store.Rows[*models.Media](tx.Tx, rows)
	defer cursor.CloseRows()

	return cursor.List()
}

func (tx *Txn) UpdateTestCaseVersion(version *models.TestCaseVersion) error {
	if b, ok := tx.Tx.(TestCaseVersionStore); ok {
		return b.UpdateTestCaseVersion(version)
	}
	return crud.TestCaseVersions.Update(tx.Tx, version)
}

func (tx *Txn) DeleteTestCaseVersion(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(TestCaseVersionStore); ok {
		return b.DeleteTestCaseVersion(id)
	}
	return crud.TestCaseVersions.Delete(tx.Tx, sql.Named("id", id))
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

func (s *Store) RetrieveLatestTestCaseVersion(ctx context.Context, testcaseID ulid.ULID) (version *models.TestCaseVersion, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		version, terr = tx.RetrieveLatestTestCaseVersion(testcaseID)
		return terr
	})
	return version, err
}

func (s *Store) RetrieveVersionForTestCase(ctx context.Context, testcaseID ulid.ULID, version int) (out *models.TestCaseVersion, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		out, terr = tx.RetrieveVersionForTestCase(testcaseID, version)
		return terr
	})
	return out, err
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
