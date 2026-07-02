package postgres

import (
	"context"
	"database/sql"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// MCP Resource Transaction Methods
//===========================================================================

const (
	listMCPResourcesSQL = "SELECT id, integration_id, meta, description, mime_type, name, size, title, uri, annotations, created, modified FROM mcp_resources_v1 WHERE integration_id=$1"
)

func (t *Tx) ListMCPResources(integrationID ulid.ULID, page *models.ULIDCursor) (out *models.MCPResourcePage, err error) {
	span, spanEnd := t.Span("listMCPResources", concatAttrs(teltrace.UlidAttrs("integration.id", integrationID), ulidCursorAttrs(page))...)
	defer func() { spanEnd("listed MCP resources", err) }()

	// TODO: Handle pagination
	out = &models.MCPResourcePage{
		Resources: make([]*models.MCPResource, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listMCPResourcesSQL, integrationID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		resource := &models.MCPResource{}
		if err = resource.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Resources = append(out.Resources, resource)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("resources.count", len(out.Resources)))
	return out, nil
}

const (
	createMCPResourceSQL = "INSERT INTO mcp_resources_v1 (id, integration_id, meta, description, mime_type, name, size, title, uri, annotations, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)"
)

func (t *Tx) CreateMCPResource(in *models.MCPResource) (err error) {
	span, spanEnd := t.Span("createMCPResource", teltrace.UlidAttrs("integration.id", in.IntegrationID)...)
	defer func() { spanEnd("created MCP resource", err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return dbe(err)
	}
	span.SetAttributes(concatAttrs(teltrace.UlidAttrs("mcp_resource.id", in.ID), teltrace.UlidAttrs("integration.id", in.IntegrationID))...)

	if _, err = t.Exec(createMCPResourceSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveMCPResourceByIDSQL = "SELECT id, integration_id, meta, description, mime_type, name, size, title, uri, annotations, created, modified FROM mcp_resources_v1 WHERE id=$1"
)

func (t *Tx) RetrieveMCPResource(resourceID ulid.ULID) (out *models.MCPResource, err error) {
	span, spanEnd := t.Span("retrieveMCPResource", teltrace.UlidAttrs("mcp_resource.id", resourceID)...)
	defer func() { spanEnd("retrieved MCP resource", err) }()

	if resourceID.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.MCPResource{}
	if err = out.Scan(t.QueryRow(retrieveMCPResourceByIDSQL, resourceID)); err != nil {
		return nil, dbe(err)
	}
	span.SetAttributes(concatAttrs(teltrace.UlidAttrs("mcp_resource.id", out.ID), teltrace.UlidAttrs("integration.id", out.IntegrationID))...)
	return out, nil
}

const (
	UpdateMCPResourceSQL = "UPDATE mcp_resources_v1 SET meta=$1, description=$2, mime_type=$3, name=$4, size=$5, title=$6, uri=$7, annotations=$8, modified=$9 WHERE id=$10"
)

func (t *Tx) UpdateMCPResource(in *models.MCPResource) (err error) {
	_, spanEnd := t.Span("updateMCPResource", concatAttrs(teltrace.UlidAttrs("mcp_resource.id", in.ID), teltrace.UlidAttrs("integration.id", in.IntegrationID))...)
	defer func() { spanEnd("updated MCP resource", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return dbe(err)
	}

	var result sql.Result
	if result, err = t.Exec(UpdateMCPResourceSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteMCPResourceSQL = "DELETE FROM mcp_resources_v1 WHERE id=$1"
)

func (t *Tx) DeleteMCPResource(resourceID ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteMCPResource", teltrace.UlidAttrs("mcp_resource.id", resourceID)...)
	defer func() { spanEnd("deleted MCP resource", err) }()

	if resourceID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteMCPResourceSQL, resourceID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// MCP Resource Store Methods
//===========================================================================

func (s *Store) ListMCPResources(ctx context.Context, integrationID ulid.ULID, page *models.ULIDCursor) (out *models.MCPResourcePage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListMCPResources(integrationID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) CreateMCPResource(ctx context.Context, in *models.MCPResource) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateMCPResource(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveMCPResource(ctx context.Context, resourceID ulid.ULID) (out *models.MCPResource, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveMCPResource(resourceID); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateMCPResource(ctx context.Context, in *models.MCPResource) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateMCPResource(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteMCPResource(ctx context.Context, resourceID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteMCPResource(resourceID); err != nil {
		return err
	}

	return tx.Commit()
}
