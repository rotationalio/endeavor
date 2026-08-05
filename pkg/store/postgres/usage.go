package postgres

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/crud"
	usageinternal "go.rtnl.ai/endeavor/pkg/store/internal"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

const (
	selectIntegrationUsageSQL = `SELECT usage_id FROM integrations WHERE id = :id`
	selectUsageForUpdateSQL   = `SELECT id, invocations, errors, latency, input_tokens, output_tokens, total_tokens, api_cost, energy_cost, created, modified FROM usage WHERE id = :id FOR UPDATE`
)

// Implements UsageStoreBackend.UpdateUsage
func (t *tx) UpdateUsage(usage *models.Usage) error {
	return crud.Usage.Update(t, usage)
}

// Implements UsageStoreBackend.DeleteUsage
func (t *tx) DeleteUsage(id ulid.ULID) (sql.Result, error) {
	return crud.Usage.Delete(t, sql.Named("id", id))
}

// Implements UsageStoreBackend.AggregateUsages
func (t *tx) AggregateUsages(delta *models.Usage, usageIDs []ulid.ULID) error {
	// We don't need to provide a locking function for Posgres because the SQL
	// locks the rows with a FOR UPDATE.
	return usageinternal.AggregateUsages(t.Tx, delta, usageIDs, selectUsageForUpdateSQL, nil)
}

// Implements UsageStoreBackend.RecordToolUsage
func (t *tx) RecordToolUsage(integrationID ulid.ULID, usage *models.Usage) error {
	var usageRef ulid.NullULID
	if err := t.QueryRow(selectIntegrationUsageSQL, sql.Named("id", integrationID)).Scan(&usageRef); err != nil {
		return err
	}
	usageID := usageRef.ULID
	if !usageRef.Valid {
		var err error
		if usageID, err = usageinternal.Ensure(t.Tx, usageRef, "integrations", integrationID); err != nil {
			return err
		}
	}
	// We don't need to provide a locking function for Posgres because the SQL
	// locks the rows with a FOR UPDATE.
	return usageinternal.AggregateUsages(t.Tx, usage, []ulid.ULID{usageID}, selectUsageForUpdateSQL, nil)
}
