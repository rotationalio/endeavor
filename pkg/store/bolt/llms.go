package bolt

import (
	"context"
	"encoding/json"

	bolt "go.etcd.io/bbolt"
	dberr "go.rtnl.ai/endeavor/pkg/store/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/namespace"
	"go.rtnl.ai/ulid"
)

func listLLMs(tx *bolt.Tx, page *models.ULIDCursor) (out *models.LLMPage, err error) {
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

	out = &models.LLMPage{
		LLMs: llms,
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

func (s *Store) ListLLMs(ctx context.Context, page *models.ULIDCursor) (out *models.LLMPage, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListLLMs(ctx, page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func createLLM(tx *bolt.Tx, in *models.LLM) (err error) {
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

func (s *Store) CreateLLM(ctx context.Context, in *models.LLM) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateLLM(ctx, in); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}
	return nil
}

func getLLM(tx *bolt.Tx, id ulid.ULID) (out *models.LLM, err error) {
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

func (s *Store) GetLLM(ctx context.Context, id ulid.ULID) (out *models.LLM, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetLLM(ctx, id); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func updateLLM(tx *bolt.Tx, in *models.LLM) (err error) {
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

func (s *Store) UpdateLLM(ctx context.Context, in *models.LLM) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateLLM(ctx, in); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}
	return nil
}

func deleteLLM(tx *bolt.Tx, id ulid.ULID) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.LLMs)); bucket == nil {
		return dberr.ErrNotFound
	}

	if err = bucket.Delete(id[:]); err != nil {
		return err
	}
	return nil
}

func (s *Store) DeleteLLM(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteLLM(ctx, id); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}
	return nil
}
