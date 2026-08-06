package store

// Implements store and transaction operations for the License model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
)

const (
	licenseTable = "model_licenses"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListLicenses(filter filter.ListFilter) (tidal.Cursor[*models.License], error) {
	if b, ok := tx.Tx.(LicenseStore); ok {
		return b.ListLicenses(filter)
	}
	return crud.Licenses.List(tx.Tx, filter)
}

func (tx *Txn) CreateLicense(license *models.License) (_ sql.Result, err error) {
	if b, ok := tx.Tx.(LicenseStore); ok {
		return b.CreateLicense(license)
	}

	if license.Slug, err = tx.uniqueSlug(license.Name, license.Slug, licenseTable, license.ID); err != nil {
		return nil, err
	}
	return crud.Licenses.Create(tx.Tx, license)
}

// RetrieveLicense retrieves a license by its ULID.
func (tx *Txn) RetrieveLicense(ulidOrSlug any) (_ *models.License, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(LicenseStore); ok {
		return b.RetrieveLicense(arg)
	}

	return crud.Licenses.Retrieve(tx.Tx, arg)
}

func (tx *Txn) UpdateLicense(license *models.License) (err error) {
	if b, ok := tx.Tx.(LicenseStore); ok {
		return b.UpdateLicense(license)
	}

	if license.Slug, err = tx.uniqueSlug(license.Name, license.Slug, licenseTable, license.ID); err != nil {
		return err
	}
	return crud.Licenses.Update(tx.Tx, license)
}

func (tx *Txn) DeleteLicense(ulidOrSlug any) (_ sql.Result, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(LicenseStore); ok {
		return b.DeleteLicense(arg)
	}
	return crud.Licenses.Delete(tx.Tx, arg)
}

//===========================================================================
// Store Methods
//===========================================================================

// TODO: have the ListLicenses method return a tidal.Page[*models.License] so that
// we can close the transaction and do a complete read of the tidal page. For
// now, we just return the list of licenses.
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
func (s *Store) RetrieveLicense(ctx context.Context, ulidOrSlug any) (license *models.License, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		license, terr = tx.RetrieveLicense(ulidOrSlug)
		return terr
	})
	return license, err
}

func (s *Store) UpdateLicense(ctx context.Context, license *models.License) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateLicense(license)
	})
}

func (s *Store) DeleteLicense(ctx context.Context, ulidOrSlug any) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteLicense(ulidOrSlug)
		return err
	})
}
