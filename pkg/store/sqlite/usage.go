package sqlite

import (
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/crud"
	usageinternal "go.rtnl.ai/endeavor/pkg/store/internal"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/ulid"
)

const (
	selectIntegrationUsageSQL = `SELECT usage_id FROM integrations WHERE id = :id`
	retrieveUsageSQL          = `SELECT id, invocations, errors, latency, input_tokens, output_tokens, total_tokens, api_cost, energy_cost, created, modified FROM usage WHERE id = :id`
)

func (t *tx) UpdateUsage(usage *models.Usage) error {
	keys := [][]byte{usage.ID.Bytes()}
	t.Lock(keys...)
	defer t.Unlock(keys...)

	return crud.Usage.Update(t.Tx, usage)
}

func (t *tx) DeleteUsage(id ulid.ULID) (sql.Result, error) {
	keys := [][]byte{id.Bytes()}
	t.Lock(keys...)
	defer t.Unlock(keys...)

	return crud.Usage.Delete(t.Tx, sql.Named("id", id))
}

func (t *tx) AggregateUsages(delta *models.Usage, usageIDs []ulid.ULID) error {
	return usageinternal.AggregateUsages(t.Tx, delta, usageIDs, retrieveUsageSQL,
		func(id ulid.ULID, update func() error) error {
			keys := [][]byte{id.Bytes()}
			t.Lock(keys...)
			defer t.Unlock(keys...)
			return update()
		})
}

func (t *tx) RecordToolUsage(integrationID ulid.ULID, in *models.Usage) error {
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
	return usageinternal.AggregateUsages(t.Tx, in, []ulid.ULID{usageID}, retrieveUsageSQL,
		func(id ulid.ULID, update func() error) error {
			keys := [][]byte{id.Bytes()}
			t.Lock(keys...)
			defer t.Unlock(keys...)
			return update()
		})
}
