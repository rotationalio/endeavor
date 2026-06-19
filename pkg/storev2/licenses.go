package store

// Implements store and transaction operations for the License model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var licenses *tidal.CRUD[*models.License] = tidal.New[*models.License]("licenses")

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListLicenses(ctx context.Context, filter filter.ListFilter) (out []*models.License, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.License]
		if cursor, terr = tx.ListLicenses(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateLicense(ctx context.Context, license *models.License) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateLicense(license)
		return err
	})
}

// RetrieveLicense retrieves a license by its ULID.
func (s *Store) RetrieveLicense(ctx context.Context, id ulid.ULID) (license *models.License, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		license, terr = tx.RetrieveLicense(id)
		return terr
	})
	return license, err
}

func (s *Store) UpdateLicense(ctx context.Context, license *models.License) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateLicense(license)
	})
}

func (s *Store) DeleteLicense(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteLicense(id)
		return err
	})
}

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListLicenses(filter filter.ListFilter) (tidal.Cursor[*models.License], error) {
	if b, ok := tx.Tx.(LicenseStore); ok {
		return b.ListLicenses(filter)
	}
	return licenses.List(tx.Tx, filter)
}

func (tx *Txn) CreateLicense(license *models.License) (sql.Result, error) {
	if b, ok := tx.Tx.(LicenseStore); ok {
		return b.CreateLicense(license)
	}
	result, err := licenses.Create(tx.Tx, license)
	return result, tx.mapErr(err)
}

// RetrieveLicense retrieves a license by its ULID.
func (tx *Txn) RetrieveLicense(id ulid.ULID) (*models.License, error) {
	if b, ok := tx.Tx.(LicenseStore); ok {
		return b.RetrieveLicense(id)
	}
	license, err := licenses.Retrieve(tx.Tx, sql.Named("id", id))
	return license, tx.mapErr(err)
}

func (tx *Txn) UpdateLicense(license *models.License) error {
	if b, ok := tx.Tx.(LicenseStore); ok {
		return b.UpdateLicense(license)
	}
	return tx.mapErr(licenses.Update(tx.Tx, license))
}

func (tx *Txn) DeleteLicense(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(LicenseStore); ok {
		return b.DeleteLicense(id)
	}
	result, err := licenses.Delete(tx.Tx, sql.Named("id", id))
	return result, tx.mapErr(err)
}
