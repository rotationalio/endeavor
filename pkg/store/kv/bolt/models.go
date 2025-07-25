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

func listModels(tx *bolt.Tx, page *models.ULIDCursor) (out *models.ModelPage, err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.LLMs)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	cursor := NewPageCursor(bucket, page)
	llms := make([]*models.LLM, 0)
	numObjects := uint32(0)
	for cursor.Next() {
		llm := &models.LLM{}
		if err = json.Unmarshal(cursor.Value(), llm); err != nil {
			return nil, err
		}

		numObjects++
		if page != nil && numObjects > page.PageSize() {
			continue
		}

		llms = append(llms, llm)
	}

	out = &models.ModelPage{
		Models: llms,
	}
	if page != nil {
		if len(llms) > 0 {
			out.Page = models.NewPage(page, llms[0].ID, llms[len(llms)-1].ID, numObjects)
		} else {
			out.Page = models.NewPage(page, ulid.Null, ulid.Null, numObjects)
		}
	}
	return out, nil
}

func (s *Store) ListModels(ctx context.Context, page *models.ULIDCursor) (out *models.ModelPage, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListModels(ctx, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func createModel(tx *bolt.Tx, in *models.LLM) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.LLMs)); bucket == nil {
		return dberr.ErrNotFound
	}

	data, err := json.Marshal(in)
	if err != nil {
		return err
	}

	if err = bucket.Put(in.ID[:], data); err != nil {
		return err
	}
	return nil
}

func (s *Store) CreateModel(ctx context.Context, in *models.LLM) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateModel(ctx, in); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}
	return nil
}

func getModel(tx *bolt.Tx, id ulid.ULID) (out *models.LLM, err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.LLMs)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	data := bucket.Get(id[:])
	if data == nil {
		return nil, dberr.ErrNotFound
	}

	out = &models.LLM{}
	if err = json.Unmarshal(data, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) GetModel(ctx context.Context, id ulid.ULID) (out *models.LLM, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetModel(ctx, id); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func updateModel(tx *bolt.Tx, in *models.LLM) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.LLMs)); bucket == nil {
		return dberr.ErrNotFound
	}

	data, err := json.Marshal(in)
	if err != nil {
		return err
	}

	if err = bucket.Put(in.ID[:], data); err != nil {
		return err
	}
	return nil
}

func (s *Store) UpdateModel(ctx context.Context, in *models.LLM) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateModel(ctx, in); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}
	return nil
}

func deleteModel(tx *bolt.Tx, id ulid.ULID) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.LLMs)); bucket == nil {
		return dberr.ErrNotFound
	}

	if err = bucket.Delete(id[:]); err != nil {
		return err
	}
	return nil
}

func (s *Store) DeleteModel(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteModel(ctx, id); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}
	return nil
}
