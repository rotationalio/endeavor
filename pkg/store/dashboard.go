package store

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

const (
	operationMetricsSQL = `SELECT
	(SELECT COUNT(*) FROM agents) AS agent_count,
	(SELECT COUNT(*) FROM users) AS team_member_count,
	(SELECT COUNT(*) FROM generations) AS generation_count,
	(SELECT api_cost FROM usage WHERE id = :id) AS api_cost
	`
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) RetrieveOperationMetrics() (metrics *models.OperationMetrics, err error) {
	metrics = &models.OperationMetrics{}
	if err = metrics.Scan(tx.QueryRow(operationMetricsSQL, sql.Named("id", config.GlobalUsageMetricsID))); err != nil {
		return nil, err
	}
	return metrics, nil
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) RetrieveOperationMetrics(ctx context.Context) (metrics *models.OperationMetrics, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		metrics, terr = tx.RetrieveOperationMetrics()
		return terr
	})
	return metrics, err
}
