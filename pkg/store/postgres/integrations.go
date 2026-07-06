package postgres

import (
	"context"
	"database/sql"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Integration Transaction Methods
//===========================================================================

const (
	listIntegrationsSQL = "SELECT id, meta, name, endpoint, category, protocol_version, capabilities, server_info, instructions, status, last_refresh, created, modified FROM integrations_v1"
)

func (t *Tx) ListIntegrations(page *models.ULIDCursor) (out *models.IntegrationsPage, err error) {
	span, spanEnd := t.Span("listIntegrations", ulidCursorAttrs(page)...)
	defer func() { spanEnd("listed integrations", err) }()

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

	span.SetAttributes(attribute.Int("integrations.count", len(out.Integrations)))
	return out, nil
}

const (
	createIntegrationSQL = "INSERT INTO integrations_v1 (id, meta, name, endpoint, category, protocol_version, capabilities, server_info, instructions, status, last_refresh, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)"
)

func (t *Tx) CreateIntegration(in *models.Integration) (err error) {
	span, spanEnd := t.Span("createIntegration")
	defer func() { spanEnd("created integration", err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	// Prepare the integration to insert into the database.
	if _, err = in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(teltrace.UlidAttrs("integration.id", in.ID)...)

	if _, err = t.Exec(createIntegrationSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveIntegrationByIDSQL          = "SELECT id, meta, name, endpoint, category, protocol_version, capabilities, server_info, instructions, status, last_refresh, created, modified FROM integrations_v1 WHERE id=$1"
	retrieveIntegrationByIDForUpdateSQL = "SELECT id, meta, name, endpoint, category, protocol_version, capabilities, server_info, instructions, status, last_refresh, created, modified FROM integrations_v1 WHERE id=$1 FOR UPDATE"
)

func (t *Tx) RetrieveIntegration(id ulid.ULID) (out *models.Integration, err error) {
	span, spanEnd := t.Span("retrieveIntegration", teltrace.UlidAttrs("integration.id", id)...)
	defer func() { spanEnd("retrieved integration", err) }()

	if id.IsZero() {
		return nil, errors.ErrMissingID
	}
	out = &models.Integration{}
	if err = out.Scan(t.QueryRow(retrieveIntegrationByIDSQL, id)); err != nil {
		return nil, dbe(err)
	}
	span.SetAttributes(teltrace.UlidAttrs("integration.id", out.ID)...)
	return out, nil
}

const (
	updateIntegrationSQL = "UPDATE integrations_v1 SET meta=$1, name=$2, endpoint=$3, category=$4, protocol_version=$5, capabilities=$6, server_info=$7, instructions=$8, status=$9, last_refresh=$10, modified=$11 WHERE id=$12"
)

func (t *Tx) UpdateIntegration(in *models.Integration) (err error) {
	span, spanEnd := t.Span("updateIntegration", teltrace.UlidAttrs("integration.id", in.ID)...)
	defer func() { spanEnd("updated integration", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(enumStringAttr("integration.status", in.Status))

	var result sql.Result
	if result, err = t.Exec(updateIntegrationSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const updateIntegrationStatusSQL = "UPDATE integrations_v1 SET status=$1, modified=$2 WHERE id=$3"

func (t *Tx) UpdateIntegrationStatus(id ulid.ULID, status enum.IntegrationStatus) (err error) {
	span, spanEnd := t.Span("updateIntegrationStatus", teltrace.UlidAttrs("integration.id", id)...)
	defer func() { spanEnd("updated integration status", err) }()

	if id.IsZero() {
		return errors.ErrMissingID
	}
	span.SetAttributes(enumStringAttr("integration.status", status))

	mod := time.Now().UTC()
	var result sql.Result
	if result, err = t.Exec(updateIntegrationStatusSQL, status, mod, id); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

// AtomicUpdateIntegrationStatus updates the status of an integration atomically,
// ensuring that the status is already set to expect before updating to next.
func (t *Tx) AtomicUpdateIntegrationStatus(id ulid.ULID, expect, next enum.IntegrationStatus) (err error) {
	span, spanEnd := t.Span("atomicUpdateIntegrationStatus", teltrace.UlidAttrs("integration.id", id)...)
	defer func() { spanEnd("atomically updated integration status", err) }()

	if id.IsZero() {
		return errors.ErrMissingID
	}
	span.SetAttributes(
		enumStringAttr("integration.status.expect", expect),
		enumStringAttr("integration.status.next", next),
	)

	cur := &models.Integration{}
	if err = cur.Scan(t.QueryRow(retrieveIntegrationByIDForUpdateSQL, id)); err != nil {
		return dbe(err)
	}
	if cur.Status != expect {
		return errors.ErrCASFailed
	}

	mod := time.Now().UTC()
	var result sql.Result
	if result, err = t.Exec(updateIntegrationStatusSQL, next, mod, id); err != nil {
		return dbe(err)
	}
	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteIntegrationSQL = "DELETE FROM integrations_v1 WHERE id=$1"
)

func (t *Tx) DeleteIntegration(id ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteIntegration", teltrace.UlidAttrs("integration.id", id)...)
	defer func() { spanEnd("deleted integration", err) }()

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

func (s *Store) RetrieveIntegration(ctx context.Context, id ulid.ULID) (out *models.Integration, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveIntegration(id); err != nil {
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

func (s *Store) UpdateIntegrationStatus(ctx context.Context, id ulid.ULID, status enum.IntegrationStatus) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateIntegrationStatus(id, status); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) AtomicUpdateIntegrationStatus(ctx context.Context, id ulid.ULID, expect, next enum.IntegrationStatus) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.AtomicUpdateIntegrationStatus(id, expect, next); err != nil {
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
