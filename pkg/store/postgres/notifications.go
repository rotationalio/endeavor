package postgres

import (
	"context"
	"database/sql"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/endeavor/pkg/telemetry/attrs"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Notification Transaction Methods
//===========================================================================

const (
	listNotificationsSQL = `
	WITH counts AS (
	  SELECT
		  COUNT(*) AS total_count,
			COUNT(*) FILTER (WHERE NOT is_read) AS unread_count
		FROM notifications_v1
		WHERE recipient_id=$1
	)
	SELECT n.id, n.sender_id, n.recipient_id, n.type, n.title, n.message, n.is_read, n.reference, n.reference_id, n.created, n.modified,
	c.total_count, c.unread_count
	FROM notifications_v1 n, counts c
	WHERE n.recipient_id=$1
	ORDER BY n.created DESC
	`
)

func (t *Tx) ListNotifications(recipientID ulid.ULID, page *models.ULIDCursor) (out *models.NotificationPage, err error) {
	kvs := []attribute.KeyValue{attrs.ULID(resource.Notification, recipientID)}
	kvs = append(kvs, ulidCursorAttrs(page)...)
	span, spanEnd := t.Span("listNotifications", kvs...)
	defer func() { spanEnd("listed notifications", err) }()

	if recipientID.IsZero() {
		return nil, errors.ErrMissingRecipient
	}

	// TODO: Handle pagination
	out = &models.NotificationPage{
		Notifications: make([]*models.Notification, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listNotificationsSQL, recipientID); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	// Set the firstRow flag to true so that we can set the counts on the first row.
	firstRow := true
	for rows.Next() {
		notification := &models.Notification{}
		var total, unread int64

		if total, unread, err = notification.ScanCounts(rows); err != nil {
			return nil, dbe(err)
		}

		// Set the counts on the first row and then set the firstRow flag to false
		// so that they aren't overwritten on subsequent rows.
		if firstRow {
			out.Counts.TotalCount = total
			out.Counts.UnreadCount = unread
			firstRow = false
		}

		out.Notifications = append(out.Notifications, notification)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("notifications.count", len(out.Notifications)))
	return out, nil
}

const (
	createNotificationSQL = "INSERT INTO notifications_v1 (id, sender_id, recipient_id, type, title, message, is_read, reference, reference_id, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)"
)

func (t *Tx) CreateNotification(in *models.Notification) (err error) {
	span, spanEnd := t.Span("createNotification", attrs.ULID(resource.Notification, in.RecipientID))
	defer func() { spanEnd("created notification", err) }()

	// Prepare the notification to insert into the database.
	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	post := []attribute.KeyValue{attrs.ULID(resource.Notification, in.ID), attrs.ULID(resource.Notification, in.RecipientID)}
	if in.SenderID.Valid {
		post = append(post, attrs.String("sender", in.SenderID.ULID.String()))
	}
	post = append(post, enumStringAttr("notification.type", in.Type))
	span.SetAttributes(post...)

	if _, err = t.Exec(createNotificationSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveNotificationSQL = "SELECT id, sender_id, recipient_id, type, title, message, is_read, reference, reference_id, created, modified FROM notifications_v1 WHERE id=$1"
)

func (t *Tx) RetrieveNotification(id ulid.ULID) (out *models.Notification, err error) {
	span, spanEnd := t.Span("retrieveNotification", attrs.ULID(resource.Notification, id))
	defer func() { spanEnd("retrieved notification", err) }()

	if id.IsZero() {
		return nil, errors.ErrMissingID
	}

	out = &models.Notification{}
	if err = out.Scan(t.QueryRow(retrieveNotificationSQL, id)); err != nil {
		return nil, dbe(err)
	}
	post := []attribute.KeyValue{attrs.ULID(resource.Notification, out.ID), attrs.ULID(resource.Notification, out.RecipientID)}
	if out.SenderID.Valid {
		post = append(post, attrs.String("sender", out.SenderID.ULID.String()))
	}
	span.SetAttributes(post...)
	return out, nil
}

const (
	updateNotificationSQL = "UPDATE notifications_v1 SET sender_id=$1, recipient_id=$2, type=$3, title=$4, message=$5, is_read=$6, reference=$7, reference_id=$8, modified=$9 WHERE id=$10"
)

func (t *Tx) UpdateNotification(in *models.Notification) (err error) {
	_, spanEnd := t.Span("updateNotification", attrs.ULID(resource.Notification, in.ID), attrs.ULID(resource.Notification, in.RecipientID))
	defer func() { spanEnd("updated notification", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result sql.Result
	if result, err = t.Exec(updateNotificationSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteNotificationSQL = "DELETE FROM notifications_v1 WHERE id=$1"
)

func (t *Tx) DeleteNotification(id ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteNotification", attrs.ULID(resource.Notification, id))
	defer func() { spanEnd("deleted notification", err) }()

	if id.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteNotificationSQL, id); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// Notification Store Methods
//===========================================================================

func (s *Store) ListNotifications(ctx context.Context, recipientID ulid.ULID, page *models.ULIDCursor) (out *models.NotificationPage, err error) {
	var tx *Tx
	if recipientID.IsZero() {
		return nil, errors.ErrMissingRecipient
	}

	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListNotifications(recipientID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) CreateNotification(ctx context.Context, in *models.Notification) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateNotification(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveNotification(ctx context.Context, id ulid.ULID) (out *models.Notification, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveNotification(id); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateNotification(ctx context.Context, in *models.Notification) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateNotification(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteNotification(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteNotification(id); err != nil {
		return err
	}

	return tx.Commit()
}
