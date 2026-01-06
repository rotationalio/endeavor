package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
)

//===========================================================================
// Dashboard Summary Transaction Methods
//===========================================================================

func (t *Tx) RetrieveMainDashboardSummary(numNewestAgents int64) (summary *models.MainDashboardSummary, err error) {
	return nil, errors.ErrNotImplemented
}

//===========================================================================
// Dashboard Summary Store Methods
//===========================================================================

func (s *Store) RetrieveMainDashboardSummary(ctx context.Context, numNewestAgents int64) (summary *models.MainDashboardSummary, err error) {
	return nil, errors.ErrNotImplemented
}
