package sqlite

import (
	"database/sql"
	"fmt"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/ulid"
)

const (
	retrieveUsageSQL   = `SELECT id, invocations, errors, latency, input_tokens, output_tokens, total_tokens, api_cost, energy_cost, created, modified FROM usage WHERE id = :id`
	retrieveUsageIDSQL = `SELECT usage_id FROM %s WHERE id = :id`
)

func (t *tx) UpdateUsage(usage *models.Usage) error {
	keys := [][]byte{usage.ID.Bytes()}
	t.Lock(keys...)
	defer t.Unlock(keys...)

	return crud.Usage.Update(t.Tx, usage)
}

func (t *tx) DeleteUsage(usage *models.Usage) (sql.Result, error) {
	keys := [][]byte{usage.ID.Bytes()}
	t.Lock(keys...)
	defer t.Unlock(keys...)

	return crud.Usage.Delete(t.Tx, sql.Named("id", usage.ID))
}

func (t *tx) AggregateUsage(usage *models.Usage) error {
	keys := [][]byte{usage.ID.Bytes()}
	t.Lock(keys...)
	defer t.Unlock(keys...)

	// Retrieve the usage for update
	row := &models.Usage{}
	if err := row.Scan(tidal.Retrieve, t.QueryRow(retrieveUsageSQL, sql.Named("id", usage.ID))); err != nil {
		return err
	}

	// Aggregate the usage
	row.Invocations += usage.Invocations
	row.Errors += usage.Errors
	row.Latency.Append(&usage.Latency)
	row.InputTokens.Append(&usage.InputTokens)
	row.OutputTokens.Append(&usage.OutputTokens)
	row.TotalTokens.Append(&usage.TotalTokens)
	row.APICost.Append(&usage.APICost)
	row.EnergyCost.Append(&usage.EnergyCost)
	row.Modified = fields.TimeNow()

	return crud.Usage.Update(t.Tx, row)
}

func (t *tx) RecordUsage(ref resource.Reference, in *models.Generation) (err error) {
	// Retrieve the usage ID from the reference
	usageID := ulid.ULID{}
	query := fmt.Sprintf(retrieveUsageIDSQL, ref.TableName())
	if err = t.QueryRow(query, sql.Named("id", ref.ID)).Scan(&usageID); err != nil {
		return err
	}

	keys := [][]byte{usageID.Bytes()}
	t.Lock(keys...)
	defer t.Unlock(keys...)

	// Retrieve the usage for update
	usage := &models.Usage{}
	if err = usage.Scan(tidal.Retrieve, t.QueryRow(retrieveUsageSQL, sql.Named("id", usageID))); err != nil {
		return err
	}

	// TODO: Aggregate usage counts for tasks, agents, and global
	usage.Invocations += 1
	if in.Latency.Valid {
		usage.Latency.Update(time.Duration(in.Latency.Int64))
	}
	if in.InputTokens.Valid {
		usage.InputTokens.Update(in.InputTokens.Int64)
	}
	if in.OutputTokens.Valid {
		usage.OutputTokens.Update(in.OutputTokens.Int64)
	}
	if in.TotalTokens.Valid {
		usage.TotalTokens.Update(in.TotalTokens.Int64)
	}
	if in.APICost.Valid {
		usage.APICost.Update(in.APICost.Float64)
	}
	if in.EnergyCost.Valid {
		usage.EnergyCost.Update(in.EnergyCost.Float64)
	}
	usage.Modified = fields.TimeNow()

	return crud.Usage.Update(t.Tx, usage)
}
