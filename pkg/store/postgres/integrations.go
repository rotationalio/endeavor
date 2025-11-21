package postgres

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/randstr"
	"go.rtnl.ai/x/slugify"
)

//===========================================================================
// Integration Transaction Methods
//===========================================================================

const (
	listIntegrationsSQL = "SELECT id, name, endpoint, category, protocol_version, capabilities, server_info, instructions, slug, status, created, modified FROM integrations"
)

func (t *Tx) ListIntegrations(page *models.ULIDCursor) (out *models.IntegrationsPage, err error) {
	// TODO: handle pagination with page cursor
	out = &models.IntegrationsPage{
		Integrations: make([]*models.Integration, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listIntegrationsSQL); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		integration := &models.Integration{}
		if err = integration.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Integrations = append(out.Integrations, integration)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	createIntegrationSQL = "INSERT INTO integrations (id, name, endpoint, category, protocol_version, capabilities, server_info, instructions, slug, status, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)"
)

func (t *Tx) CreateIntegration(in *models.Integration) (err error) {
	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	// Before prepare (which will slugify the integration title without uniqueness checks); perform the unique slug creation.
	if in.Slug == "" {
		if in.Slug, err = t.SlugifyIntegration(in.Name); err != nil {
			return err
		}
	}

	// Prepare the integration to insert into the database.
	if _, err = in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createIntegrationSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	integrationExistsByIDSQL   = "SELECT id FROM integrations WHERE id=$1"
	integrationExistsBySlugSQL = "SELECT id FROM integrations WHERE slug=$1"
)

func (t *Tx) IntegrationExists(identifier any) (integrationID ulid.ULID, err error) {
	var (
		stmt string
		arg  any
	)

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return integrationID, errors.ErrMissingID
		}

		stmt = integrationExistsByIDSQL
		arg = v
	case string:
		if v == "" {
			return integrationID, errors.ErrMissingID
		}

		stmt = integrationExistsBySlugSQL
		arg = v
	default:
		return integrationID, errors.ErrInvalidIdentifier
	}

	if err = t.QueryRow(stmt, arg).Scan(&integrationID); err != nil {
		return integrationID, dbe(err)
	}

	return integrationID, nil
}

const (
	integrationSlugExistsSQL = "SELECT COUNT(id) AS exists FROM integrations WHERE slug=$1"
)

func (t *Tx) SlugifyIntegration(title string) (slug string, err error) {
	if title == "" {
		return "", errors.ErrEmptySlug
	}

	// Create a closure for executing the slug existence check.
	var exists bool
	checkSlugExists := func() {
		var count int
		if err = t.QueryRow(integrationSlugExistsSQL, slug).Scan(&count); err != nil {
			exists = false
			err = dbe(err)
			return
		}
		exists = count > 0
	}

	// Try the base slug without modifications first.
	slug = slugify.Slugify(title)
	checkSlugExists()
	if err != nil {
		return "", err
	} else if !exists {
		return slug, nil
	}

	// Try adding an alpha suffix up to three times.
	for range 3 {
		slug = slugify.Slugify(title + " " + randstr.Alpha(4))
		checkSlugExists()
		if err != nil {
			return "", err
		} else if !exists {
			return slug, nil
		}
	}

	return "", errors.ErrSlugConstraint
}

const (
	retrieveIntegrationByIDSQL   = "SELECT id, name, endpoint, category, protocol_version, capabilities, server_info, instructions, slug, status, created, modified FROM integrations WHERE id=$1"
	retrieveIntegrationBySlugSQL = "SELECT id, name, endpoint, category, protocol_version, capabilities, server_info, instructions, slug, status, created, modified FROM integrations WHERE slug=$1"
)

func (t *Tx) RetrieveIntegration(identifier any) (out *models.Integration, err error) {
	var (
		stmt string
		arg  any
	)

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return nil, errors.ErrMissingID
		}

		stmt = retrieveIntegrationByIDSQL
		arg = v
	case string:
		if v == "" {
			return nil, errors.ErrMissingID
		}

		stmt = retrieveIntegrationBySlugSQL
		arg = v
	default:
		return nil, errors.ErrInvalidIdentifier
	}

	out = &models.Integration{}
	if err = out.Scan(t.QueryRow(stmt, arg)); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	updateIntegrationSQL = "UPDATE integrations SET name=$1, endpoint=$2, category=$3, protocol_version=$4, capabilities=$5, server_info=$6, instructions=$7, slug=$8, status=$9, modified=$10 WHERE id=$11"
)

func (t *Tx) UpdateIntegration(in *models.Integration) (err error) {
	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateIntegrationSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteIntegrationSQL = "DELETE FROM integrations WHERE id=$1"
)

func (t *Tx) DeleteIntegration(id ulid.ULID) (err error) {
	if id.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteIntegrationSQL, id); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// Integration Store Methods
//===========================================================================

func (s *Store) ListIntegrations(ctx context.Context, page *models.ULIDCursor) (out *models.IntegrationsPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListIntegrations(page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateIntegration(ctx context.Context, in *models.Integration) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateIntegration(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) IntegrationExists(ctx context.Context, identifier any) (integrationID ulid.ULID, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return ulid.Zero, err
	}
	defer tx.Rollback()

	if integrationID, err = tx.IntegrationExists(identifier); err != nil {
		return ulid.Zero, err
	}

	if err = tx.Commit(); err != nil {
		return ulid.Zero, err
	}

	return integrationID, nil
}

func (s *Store) RetrieveIntegration(ctx context.Context, identifier any) (out *models.Integration, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveIntegration(identifier); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) UpdateIntegration(ctx context.Context, in *models.Integration) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateIntegration(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteIntegration(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteIntegration(id); err != nil {
		return err
	}

	return tx.Commit()
}
