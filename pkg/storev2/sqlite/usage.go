package sqlite

import (
	"database/sql"
	"fmt"
	"time"

	"go.rtnl.ai/endeavor/pkg/storev2/crud"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/endeavor/pkg/storev2/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
	"go.rtnl.ai/x/locks"
)

const (
	retrieveUsageSQL        = `SELECT id, invocations, latency, input_tokens, output_tokens, total_tokens, api_cost, energy_cost, created, modified FROM usage WHERE id = :id`
	retrieveGenericUsageSQL = `SELECT u.id, u.invocations, u.latency, u.input_tokens, u.output_tokens, u.total_tokens, u.api_cost, u.energy_cost, u.created, u.modified FROM usage u JOIN %s AS g ON u.id = g.usage_id WHERE g.id = :id`
)

var mu = locks.New(1024)

func (t *tx) UpdateUsage(usage *models.Usage) error {
	keys := [][]byte{usage.ID.Bytes()}
	mu.Lock(keys...)
	defer mu.Unlock(keys...)

	return crud.Usage.Update(t.Tx, usage)
}

func (t *tx) DeleteUsage(usage *models.Usage) (sql.Result, error) {
	keys := [][]byte{usage.ID.Bytes()}
	mu.Lock(keys...)
	defer mu.Unlock(keys...)

	return crud.Usage.Delete(t.Tx, sql.Named("id", usage.ID))
}

func (t *tx) AggregateUsage(usage *models.Usage) error {
	keys := [][]byte{usage.ID.Bytes()}
	mu.Lock(keys...)
	defer mu.Unlock(keys...)

	// Retrieve the usage for update
	row := &models.Usage{}
	if err := row.Scan(tidal.Retrieve, t.QueryRow(retrieveUsageSQL, sql.Named("id", usage.ID))); err != nil {
		return err
	}

	// Aggregate the usage
	row.Invocations.Append(&usage.Invocations)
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
	keys := [][]byte{ref.ID.Bytes()}
	mu.Lock(keys...)
	defer mu.Unlock(keys...)

	// Retrieve the usage for update
	usage := &models.Usage{}
	query := fmt.Sprintf(retrieveGenericUsageSQL, ref.TableName())
	if err = usage.Scan(tidal.Retrieve, t.QueryRow(query, sql.Named("id", ref.ID))); err != nil {
		return err
	}

	// TODO: Aggregate usage counts for tasks, agents, and global
	usage.Invocations.Update(1)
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
