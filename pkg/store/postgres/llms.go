package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// LLM Transaction methods
//===========================================================================

const (
	listLLMsSQL = "SELECT id, name, slug, description, provider, size, created, modified FROM llms"
)

func (t *Tx) ListLLMs(page *models.ULIDCursor) (out *models.LLMPage, err error) {
	// TODO: handle pagination
	out = &models.LLMPage{
		LLMs: make([]*models.LLM, 0),
	}

	var rows pgx.Rows
	if rows, err = t.Query(listLLMsSQL); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		llm := &models.LLM{}
		if err = llm.ScanSummary(rows); err != nil {
			return nil, dbe(err)
		}
		out.LLMs = append(out.LLMs, llm)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	createLLMSQL = "INSERT INTO llms (id, name, slug, description, provider, author, published, license, endpoint, apikey_ref, size, vocab_size, context_size, input_cost, output_cost, tokens_rate, request_rate, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)"
)

func (t *Tx) CreateLLM(in *models.LLM) (err error) {
	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	if _, err = t.Exec(createLLMSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveLLMByIDSQL   = "SELECT id, name, slug, description, provider, author, published, license, endpoint, apikey_ref, size, vocab_size, context_size, input_cost, output_cost, tokens_rate, request_rate, created, modified FROM llms WHERE id=$1"
	retrieveLLMBySlugSQL = "SELECT id, name, slug, description, provider, author, published, license, endpoint, apikey_ref, size, vocab_size, context_size, input_cost, output_cost, tokens_rate, request_rate, created, modified FROM llms WHERE slug=$1"
)

func (t *Tx) RetrieveLLM(identifier any) (out *models.LLM, err error) {
	var (
		stmt string
		arg  any
	)

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return nil, errors.ErrMissingID
		}

		stmt = retrieveLLMByIDSQL
		arg = v
	case string:
		if v == "" {
			return nil, errors.ErrMissingID
		}

		stmt = retrieveLLMBySlugSQL
		arg = v
	default:
		return nil, errors.ErrInvalidIdentifier
	}

	out = &models.LLM{}
	if err = out.Scan(t.QueryRow(stmt, arg)); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

const (
	updateLLMSQL = "UPDATE llms SET name=$2, slug=$3, description=$4, provider=$5, author=$6, published=$7, license=$8, endpoint=$9, apikey_ref=$10, size=$11, vocab_size=$12, context_size=$13, input_cost=$14, output_cost=$15, tokens_rate=$16, request_rate=$17, modified=$19 WHERE id=$1"
)

func (t *Tx) UpdateLLM(in *models.LLM) (err error) {
	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}

	var result pgconn.CommandTag
	if result, err = t.Exec(updateLLMSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	if result.RowsAffected() == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteLLMSQL = "DELETE FROM llms WHERE id=$1"
)

func (t *Tx) DeleteLLM(llmID ulid.ULID) (err error) {
	if llmID.IsZero() {
		return errors.ErrMissingID
	}

	var result pgconn.CommandTag
	if result, err = t.Exec(deleteLLMSQL, llmID); err != nil {
		return dbe(err)
	}

	if result.RowsAffected() == 0 {
		return errors.ErrNotFound
	}

	return nil
}

//===========================================================================
// LLM Store methods
//===========================================================================

func (s *Store) ListLLMs(ctx context.Context, page *models.ULIDCursor) (out *models.LLMPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListLLMs(page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateLLM(ctx context.Context, in *models.LLM) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateLLM(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) RetrieveLLM(ctx context.Context, identifier any) (out *models.LLM, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveLLM(identifier); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateLLM(ctx context.Context, in *models.LLM) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateLLM(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteLLM(ctx context.Context, llmID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteLLM(llmID); err != nil {
		return err
	}

	return tx.Commit()
}
