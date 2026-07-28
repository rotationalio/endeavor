package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"go.rtnl.ai/endeavor/pkg/store/crud"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/endeavor/pkg/store/resource"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
)

const (
	selectUsageForUpdateSQL        = `SELECT id, invocations, errors, latency, input_tokens, output_tokens, total_tokens, api_cost, energy_cost, created, modified FROM usage WHERE id = :id FOR UPDATE`
	selectGenericUsageForUpdateSQL = `SELECT u.id, u.invocations, u.errors, u.latency, u.input_tokens, u.output_tokens, u.total_tokens, u.api_cost, u.energy_cost, u.created, u.modified FROM usage u JOIN %s AS g ON u.id = g.usage_id WHERE g.id = :id FOR UPDATE`
)

func (t *tx) AggregateUsage(in *models.Usage) (err error) {
	usage := &models.Usage{}
	if err = usage.Scan(tidal.Retrieve, t.QueryRow(selectUsageForUpdateSQL, sql.Named("id", in.ID))); err != nil {
		return err
	}

	usage.Invocations += in.Invocations
	usage.Errors += in.Errors
	usage.Latency.Append(&in.Latency)
	usage.InputTokens.Append(&in.InputTokens)
	usage.OutputTokens.Append(&in.OutputTokens)
	usage.TotalTokens.Append(&in.TotalTokens)
	usage.APICost.Append(&in.APICost)
	usage.EnergyCost.Append(&in.EnergyCost)
	usage.Modified = fields.TimeNow()

	return crud.Usage.Update(t.Tx, usage)
}

func (t *tx) RecordUsage(ref resource.Reference, in *models.Generation) (err error) {
	usage := &models.Usage{}
	query := fmt.Sprintf(selectGenericUsageForUpdateSQL, ref.TableName())
	if err = usage.Scan(tidal.Retrieve, t.QueryRow(query, sql.Named("id", ref.ID))); err != nil {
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
