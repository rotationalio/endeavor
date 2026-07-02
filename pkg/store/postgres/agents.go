package postgres

import (
	"context"
	"database/sql"
	"log/slog"
	"slices"

	"go.opentelemetry.io/otel/attribute"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/randstr"
	"go.rtnl.ai/x/rlog"
	"go.rtnl.ai/x/slugify"
)

//===========================================================================
// Agent Transaction Methods
//===========================================================================

const (
	listAgentsSQL = "SELECT id, name, description, slug, bao_id, created, modified FROM agents_v1"
)

func (t *Tx) ListAgents(page *models.ULIDCursor) (out *models.AgentPage, err error) {
	span, spanEnd := t.Span("listAgents", ulidCursorAttrs(page)...)
	defer func() { spanEnd("listed agents", err) }()

	// TODO: Handle pagination
	out = &models.AgentPage{
		Agents: make([]*models.Agent, 0),
	}

	var rows *sql.Rows
	if rows, err = t.Query(listAgentsSQL); err != nil {
		return nil, dbe(err)
	}
	defer rows.Close()

	for rows.Next() {
		agent := &models.Agent{}
		if err = agent.ScanSummary(rows); err != nil {
			return nil, dbe(err)
		}
		out.Agents = append(out.Agents, agent)
	}

	if err = rows.Err(); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(attribute.Int("agents.count", len(out.Agents)))
	return out, nil
}

const (
	createAgentSQL    = "INSERT INTO agents_v1 (id, name, description, slug, bao_id, created, modified) VALUES ($1, $2, $3, $4, $5, $6, $7)"
	createAgentBAOSQL = "UPDATE agents_v1 SET bao_id=$1 WHERE id=$2"
)

func (t *Tx) CreateAgent(in *models.Agent) (err error) {
	span, spanEnd := t.Span("createAgent")
	defer func() { spanEnd("created agent", err) }()

	if !in.ID.IsZero() {
		return errors.ErrNoIDOnCreate
	}

	// Before prepare (which will slugify the agent title without uniqueness checks); perform the unique slug creation.
	if in.Slug == "" {
		if in.Slug, err = t.SlugifyAgent(in.Name); err != nil {
			return err
		}
	}

	// Prepare the agent to insert into the database.
	if _, err = in.Prepare(); err != nil {
		return err
	}

	span.SetAttributes(slices.Concat(
		teltrace.UlidAttrs("agent.id", in.ID),
		[]attribute.KeyValue{slugResultAttr(in.Slug)},
	)...)

	if _, err = t.Exec(createAgentSQL, in.Params()...); err != nil {
		return dbe(err)
	}

	// Create the BAO if it was provided
	if bao, _ := in.BAO(); bao != nil {
		bao.AgentID = ulid.NullULID{ULID: in.ID, Valid: true}
		if err = t.CreateBAO(bao); err != nil {
			return err
		}

		// Update the agent with the new BAO ID
		if _, err = t.Exec(createAgentBAOSQL, bao.ID, in.ID); err != nil {
			return dbe(err)
		}

		// Make sure the internal model has the correct reference
		if err = in.SetBAO(bao); err != nil {
			return err
		}
		span.SetAttributes(teltrace.UlidAttrs("bao.id", bao.ID)...)
	}

	if err = t.RefreshDashboardSummary(nil); err != nil {
		// Refreshing the dashboard summary should not cause the op to fail
		rlog.DebugAttrs(t.ctx, "could not refresh dashboard summary",
			slog.String("operation", "CreateAgent"),
			slog.Any("err", err),
		)
	}

	return nil
}

const (
	agentExistsByIDSQL   = "SELECT id FROM agents_v1 WHERE id = $1"
	agentExistsBySlugSQL = "SELECT id FROM agents_v1 WHERE slug = $1"
)

func (t *Tx) AgentExists(identifier any) (agentID ulid.ULID, err error) {
	_, spanEnd := t.Span("agentExists", teltrace.IdentifierAttrs(identifier)...)
	defer func() { spanEnd("checked agent exists", err) }()

	var (
		stmt string
		arg  any
	)

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return agentID, errors.ErrMissingID
		}

		stmt = agentExistsByIDSQL
		arg = v
	case string:
		if v == "" {
			return agentID, errors.ErrMissingID
		}

		stmt = agentExistsBySlugSQL
		arg = v
	default:
		return agentID, errors.ErrInvalidIdentifier
	}

	if err = t.QueryRow(stmt, arg).Scan(&agentID); err != nil {
		return agentID, dbe(err)
	}

	return agentID, nil
}

const (
	agentSlugExistsSQL = "SELECT COUNT(id) AS exists FROM agents_v1 WHERE slug=$1"
)

// This is a transaction-only method to generate a unique slug from an agent title,
// checking the database to make sure the slug does not exist. The agent title is
// slugified, and if that does not exist in the database, it is returned. If it does
// exist, then an alpha suffix is added to the slug until a unique slug is found (three
// attempts maximum).
//
// NOTE: it would be easy to adapt this to an incrementing numeric suffix instead.
func (t *Tx) SlugifyAgent(title string) (slug string, err error) {
	span, spanEnd := t.Span("slugifyAgent", titlePrefixAttr(title))
	defer func() { spanEnd("resolved agent slug", err) }()

	if title == "" {
		return "", errors.ErrEmptySlug
	}

	// Create a closure for executing the slug existence check
	var exists bool
	checkSlugExists := func() {
		var count int
		if err = t.QueryRow(agentSlugExistsSQL, slug).Scan(&count); err != nil {
			exists = false
			err = dbe(err)
			return
		}
		exists = count > 0
	}

	// Try the base slug without modifications first
	slug = slugify.Slugify(title)
	checkSlugExists()
	if err != nil {
		return "", err
	} else if !exists {
		span.SetAttributes(slugResultAttr(slug))
		return slug, nil
	}

	// Try adding an alpha suffix up to three times
	for range 3 {
		slug = slugify.Slugify(title + " " + randstr.Alpha(4))
		checkSlugExists()
		if err != nil {
			return "", err
		} else if !exists {
			span.SetAttributes(slugResultAttr(slug))
			return slug, nil
		}
	}

	return "", errors.ErrSlugConstraint
}

// TODO: Add the number of deployed tasks to the retrieveAgentSQL query.
const (
	retrieveAgentIDSQL = "SELECT id FROM agents_v1 WHERE slug=$1"
	retrieveAgentSQL   = `WITH task_counts AS (
		SELECT agent_id, COUNT(*) AS task_count
		  FROM tasks_v1
		WHERE agent_id=$1
		GROUP BY agent_id
	), token_count AS (
		SELECT agent_id, SUM(input_tokens + output_tokens) AS token_sum
		  FROM tasks_v1 t
		INNER JOIN experiments_v1 e ON t.id = e.task_id
		INNER JOIN experiment_runs_v1 er ON e.id = er.experiment_id
		WHERE t.agent_id=$1
		GROUP BY t.agent_id
	), cost_counts AS (
		SELECT t.agent_id, SUM(er.total_cost) AS cost_sum
		  FROM tasks_v1 t
		INNER JOIN experiments_v1 e ON t.id = e.task_id
		INNER JOIN experiment_runs_v1 er ON e.id = er.experiment_id
		WHERE t.agent_id=$1
		GROUP BY t.agent_id
		)
		SELECT a.id, a.name, a.description, a.slug, a.bao_id, a.created, a.modified, tc.task_count, ts.token_sum, cs.cost_sum
		  FROM agents_v1 a
		LEFT JOIN task_counts tc ON a.id = tc.agent_id
		LEFT JOIN token_count ts ON a.id = ts.agent_id
		LEFT JOIN cost_counts cs ON a.id = cs.agent_id
		  WHERE a.id = $1`
)

func (t *Tx) RetrieveAgent(identifier any) (out *models.Agent, err error) {
	span, spanEnd := t.Span("retrieveAgent", teltrace.IdentifierAttrs(identifier)...)
	defer func() { spanEnd("retrieved agent", err) }()

	var agentID ulid.ULID

	switch v := identifier.(type) {
	case ulid.ULID:
		if v.IsZero() {
			return nil, errors.ErrMissingID
		}
		agentID = v
	case string:
		if v == "" {
			return nil, errors.ErrMissingID
		}

		if err = t.QueryRow(retrieveAgentIDSQL, v).Scan(&agentID); err != nil {
			return nil, dbe(err)
		}
	default:
		return nil, errors.ErrInvalidIdentifier
	}

	out = &models.Agent{}
	if err = out.Scan(t.QueryRow(retrieveAgentSQL, agentID)); err != nil {
		return nil, dbe(err)
	}
	span.SetAttributes(teltrace.UlidAttrs("agent.id", out.ID)...)

	// Retrieve the BAO if it exists
	if out.BAOID.Valid {
		var bao *models.BAO
		if bao, err = t.RetrieveBAO(out.BAOID.ULID); err != nil {
			return nil, err
		}

		if err = out.SetBAO(bao); err != nil {
			return nil, err
		}
	}
	return out, nil

}

const (
	updateAgentSQL = "UPDATE agents_v1 SET name=$1, description=$2, slug=$3, bao_id=$4, modified=$5 WHERE id=$6"
)

func (t *Tx) UpdateAgent(in *models.Agent) (err error) {
	span, spanEnd := t.Span("updateAgent", teltrace.UlidAttrs("agent.id", in.ID)...)
	defer func() { spanEnd("updated agent", err) }()

	if in.ID.IsZero() {
		return errors.ErrMissingID
	}

	// Handle the BAO if it was provided
	var baoID ulid.ULID
	if baoID, err = t.BAOExists(in.ID, ulid.Zero); err != nil && !errors.Is(err, errors.ErrNotFound) {
		return err
	}

	// If the agent has a BAO assigned, we need to ensure the provided BAO matches.
	// TODO: if the baoID is zero then it was deleted from the database; but how?
	if in.BAOID.Valid && in.BAOID.ULID != baoID {
		return errors.Join(errors.ErrConstraint, errors.New("the provided BAO does not match the one assigned to the agent"))
	}

	// Ensure the BAO ID is set on the model
	in.BAOID = ulid.NullULID{ULID: baoID, Valid: !baoID.IsZero()}

	// NOTE: if the BAO is nil then it is ignored, even if it exists in the database.
	// E.g. setting the BAO to nil on the agent will not delete it from the database.
	if bao, _ := in.BAO(); bao != nil {
		// Create the BAO if it does not exist
		if !in.BAOID.Valid {
			bao.AgentID = ulid.NullULID{ULID: in.ID, Valid: true}
			if err = t.CreateBAO(bao); err != nil {
				return err
			}

			in.BAOID = ulid.NullULID{ULID: bao.ID, Valid: true}
			if err = in.SetBAO(bao); err != nil {
				return err
			}
		} else {
			// Otherwise update the BAO if it exists
			bao.ID = in.BAOID.ULID
			if err = t.UpdateBAO(bao); err != nil {
				return err
			}

			if err = in.SetBAO(bao); err != nil {
				return err
			}
		}
	}

	// Before prepare (which will slugify the agent title without uniqueness checks); perform the unique slug creation.
	if in.Slug == "" {
		if in.Slug, err = t.SlugifyAgent(in.Name); err != nil {
			return err
		}
	}

	// Prepare the agent to update in the database.
	if _, err = in.Prepare(); err != nil {
		return err
	}
	span.SetAttributes(slugResultAttr(in.Slug))

	var result sql.Result
	if result, err = t.Exec(updateAgentSQL, in.UpdateParams()...); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	return nil
}

const (
	deleteAgentSQL = "DELETE FROM agents_v1 WHERE id=$1"
)

func (t *Tx) DeleteAgent(agentID ulid.ULID) (err error) {
	_, spanEnd := t.Span("deleteAgent", teltrace.UlidAttrs("agent.id", agentID)...)
	defer func() { spanEnd("deleted agent", err) }()

	if agentID.IsZero() {
		return errors.ErrMissingID
	}

	var result sql.Result
	if result, err = t.Exec(deleteAgentSQL, agentID); err != nil {
		return dbe(err)
	}

	if nRows, _ := result.RowsAffected(); nRows == 0 {
		return errors.ErrNotFound
	}

	if err = t.RefreshDashboardSummary(nil); err != nil {
		// Refreshing the dashboard summary should not cause the op to fail
		rlog.DebugAttrs(t.ctx, "could not refresh dashboard summary",
			slog.String("operation", "DeleteAgent"),
			slog.Any("err", err),
		)
	}

	return nil
}

//===========================================================================
// Agent Store Methods
//===========================================================================

func (s *Store) ListAgents(ctx context.Context, page *models.ULIDCursor) (out *models.AgentPage, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.ListAgents(page); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) CreateAgent(ctx context.Context, in *models.Agent) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.CreateAgent(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) AgentExists(ctx context.Context, identifier any) (agentID ulid.ULID, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return ulid.Zero, err
	}
	defer tx.Rollback()

	if agentID, err = tx.AgentExists(identifier); err != nil {
		return ulid.Zero, err
	}

	if err = tx.Commit(); err != nil {
		return ulid.Zero, err
	}
	return agentID, nil
}

func (s *Store) RetrieveAgent(ctx context.Context, identifier any) (out *models.Agent, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveAgent(identifier); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) UpdateAgent(ctx context.Context, in *models.Agent) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.UpdateAgent(in); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *Store) DeleteAgent(ctx context.Context, agentID ulid.ULID) (err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, WriteOpts); err != nil {
		return err
	}
	defer tx.Rollback()

	if err = tx.DeleteAgent(agentID); err != nil {
		return err
	}

	return tx.Commit()
}
