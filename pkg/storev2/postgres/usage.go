package postgres

import (
	"database/sql"
	"time"

	"go.rtnl.ai/endeavor/pkg/storev2/crud"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/fields"
)

const (
	selectUsageForUpdateSQL            = `SELECT id, invocations, latency, input_tokens, output_tokens, total_tokens, api_cost, energy_cost, created, modified FROM usage WHERE id = :id FOR UPDATE`
	selectTaskVersionUsageForUpdateSQL = `SELECT u.id, u.invocations, u.latency, u.input_tokens, u.output_tokens, u.total_tokens, u.api_cost, u.energy_cost, u.created, u.modified FROM usage u JOIN task_versions tv ON u.id = tv.usage_id WHERE tv.id = :task_version_id FOR UPDATE`
)

func (t *tx) AggregateUsage(in *models.Usage) (err error) {
	usage := &models.Usage{}
	if err = usage.Scan(tidal.Retrieve, t.QueryRow(selectUsageForUpdateSQL, sql.Named("id", in.ID))); err != nil {
		return err
	}

	usage.Invocations.Append(&in.Invocations)
	usage.Latency.Append(&in.Latency)
	usage.InputTokens.Append(&in.InputTokens)
	usage.OutputTokens.Append(&in.OutputTokens)
	usage.TotalTokens.Append(&in.TotalTokens)
	usage.APICost.Append(&in.APICost)
	usage.EnergyCost.Append(&in.EnergyCost)
	usage.Modified = fields.TimeNow()

	return crud.Usage.Update(t.Tx, usage)
}

func (t *tx) RecordUsage(in *models.Generation) (err error) {
	usage := &models.Usage{}
	if err = usage.Scan(tidal.Retrieve, t.QueryRow(selectTaskVersionUsageForUpdateSQL, sql.Named("task_version_id", in.TaskVersionID))); err != nil {
		return err
	}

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
