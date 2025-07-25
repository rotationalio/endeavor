package bolt

import (
	"context"
	"encoding/json"

	dberr "github.com/rotationalio/endeavor/pkg/store/errors"
	"github.com/rotationalio/endeavor/pkg/store/kv/namespace"
	"github.com/rotationalio/endeavor/pkg/store/models"
	bolt "go.etcd.io/bbolt"
	"go.rtnl.ai/ulid"
)

func createMetric(tx *bolt.Tx, metric *models.Metric) (err error) {
	// Marshal the metric to bytes
	var data []byte
	if data, err = json.Marshal(metric); err != nil {
		return err
	}

	// Store the metric in the bucket
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Metrics)); bucket == nil {
		return dberr.ErrNotFound
	}

	return bucket.Put(metric.ID[:], data)
}

func (s *Store) CreateMetric(ctx context.Context, metric *models.Metric) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateMetric(ctx, metric); err != nil {
		return err
	}

	return tx.Commit()
}

func getMetric(tx *bolt.Tx, id ulid.ULID) (out *models.Metric, err error) {
	out = &models.Metric{}

	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Metrics)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	// Fetch the metric by ID
	var data []byte
	if data = bucket.Get(id[:]); data == nil {
		return nil, dberr.ErrNotFound
	}

	// Unmarshal the metric data
	if err = json.Unmarshal(data, out); err != nil {
		return nil, err
	}

	return out, nil
}

func (s *Store) GetMetric(ctx context.Context, id ulid.ULID) (out *models.Metric, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetMetric(ctx, id); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func listMetrics(tx *bolt.Tx, taskID ulid.ULID, prevPage *models.ULIDCursor) (out *models.MetricPage, err error) {
	out = &models.MetricPage{}

	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Metrics)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	// Create a cursor for the metrics bucket
	cursor := NewPageCursor(bucket, prevPage)
	out.Metrics = make([]*models.Metric, 0)
	numObjects := uint32(0)

	for cursor.Next() {
		metric := &models.Metric{}
		if err = json.Unmarshal(cursor.Value(), metric); err != nil {
			return nil, err
		}

		if taskID.Compare(metric.TaskID) != 0 {
			continue
		}

		numObjects++
		if prevPage != nil && numObjects <= prevPage.PageSize() {
			continue
		}

		out.Metrics = append(out.Metrics, metric)
	}

	if prevPage != nil {
		if len(out.Metrics) > 0 {
			out.Page = models.NewPage(prevPage, out.Metrics[0].ID, out.Metrics[len(out.Metrics)-1].ID, numObjects)
		} else {
			out.Page = models.NewPage(prevPage, ulid.Null, ulid.Null, numObjects)
		}
	}

	return out, nil
}

func (s *Store) ListMetrics(ctx context.Context, taskID ulid.ULID, page *models.ULIDCursor) (out *models.MetricPage, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListMetrics(ctx, taskID, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}

func updateMetric(tx *bolt.Tx, metric *models.Metric) (err error) {
	// Marshal the metric to bytes
	var data []byte
	if data, err = json.Marshal(metric); err != nil {
		return err
	}

	// Store the metric in the bucket
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Metrics)); bucket == nil {
		return dberr.ErrNotFound
	}

	return bucket.Put(metric.ID[:], data)
}

func (s *Store) UpdateMetric(ctx context.Context, metric *models.Metric) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateMetric(ctx, metric); err != nil {
		return err
	}

	return tx.Commit()
}

func deleteMetric(tx *bolt.Tx, id ulid.ULID) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.Metrics)); bucket == nil {
		return dberr.ErrNotFound
	}

	if err = bucket.Delete(id[:]); err != nil {
		return err
	}

	return nil
}

func (s *Store) DeleteMetric(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteMetric(ctx, id); err != nil {
		return err
	}

	return tx.Commit()
}
