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

func createPromptTemplate(tx *bolt.Tx, in *models.PromptTemplate) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.PromptTemplates)); bucket == nil {
		return dberr.ErrNotFound
	}

	var data []byte
	if data, err = json.Marshal(in); err != nil {
		return err
	}

	if err = bucket.Put(in.ID[:], data); err != nil {
		return err
	}

	return nil
}

func (s *Store) CreatePromptTemplate(ctx context.Context, in *models.PromptTemplate) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreatePromptTemplate(ctx, in); err != nil {
		return err
	}

	return tx.Commit()
}

func getPromptTemplate(tx *bolt.Tx, id ulid.ULID) (out *models.PromptTemplate, err error) {
	out = &models.PromptTemplate{}

	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.PromptTemplates)); bucket == nil {
		return nil, dberr.ErrNotFound
	}

	var data []byte
	if data = bucket.Get(id[:]); data == nil {
		return nil, dberr.ErrNotFound
	}

	if err = json.Unmarshal(data, out); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) GetPromptTemplate(ctx context.Context, id ulid.ULID) (out *models.PromptTemplate, err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(false); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.GetPromptTemplate(ctx, id); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func updatePromptTemplate(tx *bolt.Tx, in *models.PromptTemplate) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.PromptTemplates)); bucket == nil {
		return dberr.ErrNotFound
	}

	var data []byte
	if data, err = json.Marshal(in); err != nil {
		return err
	}

	if err = bucket.Put(in.ID[:], data); err != nil {
		return err
	}

	return nil
}

func (s *Store) UpdatePromptTemplate(ctx context.Context, in *models.PromptTemplate) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdatePromptTemplate(ctx, in); err != nil {
		return err
	}

	if err = tx.Commit(); err != nil {
		return err
	}
	return nil
}

func deletePromptTemplate(tx *bolt.Tx, id ulid.ULID) (err error) {
	var bucket *bolt.Bucket
	if bucket = tx.Bucket([]byte(namespace.PromptTemplates)); bucket == nil {
		return dberr.ErrNotFound
	}

	if err = bucket.Delete(id[:]); err != nil {
		return err
	}

	return nil
}

func (s *Store) DeletePromptTemplate(ctx context.Context, id ulid.ULID) (err error) {
	var tx *Transaction
	if tx, err = s.BeginTx(true); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeletePromptTemplate(ctx, id); err != nil {
		return err
	}

	return tx.Commit()
}
