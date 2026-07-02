package postgres

import (
	"context"
	"database/sql"
	"slices"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// LLM Transaction methods
//===========================================================================

const (
	listLLMsSQL = "SELECT id, name, slug, description, provider, size, created, modified FROM llms_v1"
)

func (t *Tx) ListLLMs(page *models.ULIDCursor) (out *models.LLMPage, err error) {
	span, spanEnd := t.Span("listLLMs", ulidCursorAttrs(page)...)
	defer func() { spanEnd("listed LLMs", err) }()

	// TODO: handle pagination
	out = &models.LLMPage{
		LLMs: make([]*models.LLM, 0),
	}

	var rows *sql.Rows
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

	span.SetAttributes(attribute.Int("llms.count", len(out.LLMs)))
	return out, nil
}

const (
	createLLMSQL = "INSERT INTO llms_v1 (id, name, slug, description, provider, author, published, license, endpoint, apikey_ref, size, vocab_size, context_size, input_cost, output_cost, tokens_rate, requests_rate, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19)"
)

func (t *Tx) CreateLLM(in *models.LLM) (err error) {
	span, spanEnd := t.Span("createLLM")
	defer func() { spanEnd("created LLM", err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(slices.Concat(
		teltrace.UlidAttrs("llm.id", in.ID),
		[]attribute.KeyValue{slugResultAttr(in.Slug)},
	)...)

	if _, err = t.Exec(createLLMSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	return nil
}

const (
	retrieveLLMByIDSQL   = "SELECT id, name, slug, description, provider, author, published, license, endpoint, apikey_ref, size, vocab_size, context_size, input_cost, output_cost, tokens_rate, requests_rate, created, modified FROM llms_v1 WHERE id=$1"
	retrieveLLMBySlugSQL = "SELECT id, name, slug, description, provider, author, published, license, endpoint, apikey_ref, size, vocab_size, context_size, input_cost, output_cost, tokens_rate, requests_rate, created, modified FROM llms_v1 WHERE slug=$1"
)

func (t *Tx) RetrieveLLM(identifier any) (out *models.LLM, err error) {
	span, spanEnd := t.Span("retrieveLLM", teltrace.IdentifierAttrs(identifier)...)
	defer func() { spanEnd("retrieved LLM", err) }()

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
	span.SetAttributes(slices.Concat(
		teltrace.UlidAttrs("llm.id", out.ID),
		[]attribute.KeyValue{slugResultAttr(out.Slug)},
	)...)
	return out, nil
}

const (
	updateLLMSQL = "UPDATE llms_v1 SET name=$1, slug=$2, description=$3, provider=$4, author=$5, published=$6, license=$7, endpoint=$8, apikey_ref=$9, size=$10, vocab_size=$11, context_size=$12, input_cost=$13, output_cost=$14, tokens_rate=$15, requests_rate=$16, modified=$17 WHERE id=$18"
)

func (t *Tx) UpdateLLM(in *models.LLM) (err error) {
	span, spanEnd := t.Span("updateLLM", teltrace.UlidAttrs("llm.id", in.ID)...)
	defer func() { spanEnd("updated LLM", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	if _, err = in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(slugResultAttr(in.Slug))

	var result sql.Result
	if result, err = t.Exec(updateLLMSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteLLMSQL = "DELETE FROM llms_v1 WHERE id=$1"
)

func (t *Tx) DeleteLLM(llmID ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteLLM", teltrace.UlidAttrs("llm.id", llmID)...)
	defer func() { spanEnd("deleted LLM", err) }()

	if llmID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteLLMSQL, llmID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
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
