package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Media Transaction Methods
//===========================================================================

const (
	listMediaBaseSQL = "SELECT id, name, description, uri, content_type, file_size, checksum, created_by, converted_from, created, modified FROM media_v1"
)

func (t *Tx) ListMedia(cursor *models.MediaCursor) (out *models.MediaPage, err error) {
	span, spanEnd := t.Span("listMedia", mediaCursorAttrs(cursor)...)
	defer func() { spanEnd("listed media", err) }()

	out = &models.MediaPage{
		Page:  models.NewPage(models.NewULIDCursor(ulid.Null, ulid.Null, 0), ulid.Null, ulid.Null, 0),
		Media: make([]*models.Media, 0),
	}

	var query strings.Builder
	query.WriteString(listMediaBaseSQL)
	var args []any
	if cursor != nil {
		out.Page = models.NewPage(&cursor.ULIDCursor, ulid.Null, ulid.Null, 0)

		var conditions []string
		if cursor.ContentType != nil {
			conditions = append(conditions, fmt.Sprintf("content_type = $%d", len(args)+1))
			args = append(args, *cursor.ContentType)
		}

		if cursor.CreatedBy != nil {
			conditions = append(conditions, fmt.Sprintf("created_by = $%d", len(args)+1))
			args = append(args, *cursor.CreatedBy)
		}

		if len(conditions) > 0 {
			query.WriteString(" WHERE ")
			query.WriteString(strings.Join(conditions, " AND "))
		}
	}

	var rows *sql.Rows
	if len(args) > 0 {
		rows, err = t.Query(query.String(), args...)
	} else {
		rows, err = t.Query(query.String())
	}

	if err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		media := &models.Media{}
		if err = media.Scan(rows); err != nil {
			return nil, dbe(err)
		}
		out.Media = append(out.Media, media)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("media.count", len(out.Media)))
	return out, nil
}

const (
	createMediaSQL = "INSERT INTO media_v1 (id, name, description, uri, content_type, file_size, checksum, created_by, converted_from, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)"
)

func (t *Tx) CreateMedia(in *models.Media) (err error) {
	span, spanEnd := t.Span("createMedia")
	defer func() { spanEnd("created media", err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	kvs := []attribute.KeyValue{attrs.ULID(resource.Media, in.ID)}
	if in.CreatedBy.Valid {
		kvs = append(kvs, attrs.ULID(resource.User, in.CreatedBy.ULID))
	}
	span.SetAttributes(kvs...)

	if _, err = t.Exec(createMediaSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveMediaSQL = "SELECT id, name, description, uri, content_type, file_size, checksum, created_by, converted_from, created, modified FROM media_v1 WHERE id=$1"
)

func (t *Tx) RetrieveMedia(id ulid.ULID) (out *models.Media, err error) {
	span, spanEnd := t.Span("retrieveMedia", attrs.ULID(resource.Media, id))
	defer func() { spanEnd("retrieved media", err) }()

	if id.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.Media{}
	if err = out.Scan(t.QueryRow(retrieveMediaSQL, id)); err != nil {
		return nil, dbe(err)
	}
	kvs := []attribute.KeyValue{attrs.ULID(resource.Media, out.ID)}
	if out.CreatedBy.Valid {
		kvs = append(kvs, attrs.ULID(resource.User, out.CreatedBy.ULID))
	}
	if out.ConvertedFrom.Valid {
		kvs = append(kvs, attrs.String("media.converted_from", out.ConvertedFrom.ULID.String()))
	}
	span.SetAttributes(kvs...)
	return out, nil
}

const (
	updateMediaSQL = "UPDATE media_v1 SET name=$1, description=$2, content_type=$3, modified=$4 WHERE id=$5"
)

func (t *Tx) UpdateMedia(in *models.Media) (err error) {
	_, spanEnd := t.Span("updateMedia", attrs.ULID(resource.Media, in.ID))
	defer func() { spanEnd("updated media", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateMediaSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteMediaSQL = "DELETE FROM media_v1 WHERE id=$1"
)

func (t *Tx) DeleteMedia(id ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteMedia", attrs.ULID(resource.Media, id))
	defer func() { spanEnd("deleted media", err) }()

	if id.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteMediaSQL, id); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// Media Store Methods
//===========================================================================

func (s *Store) ListMedia(ctx context.Context, filters *models.MediaCursor) (out *models.MediaPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListMedia(filters); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateMedia(ctx context.Context, in *models.Media) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateMedia(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveMedia(ctx context.Context, id ulid.ULID) (out *models.Media, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveMedia(id); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateMedia(ctx context.Context, in *models.Media) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateMedia(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteMedia(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteMedia(id); err != nil {
		return err
	}

	return tx.Commit()
}
