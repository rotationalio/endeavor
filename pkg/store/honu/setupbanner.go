//go:build honu

package honu

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/honu/pkg/errors"
)

//===========================================================================
// Setup Banner Transaction Methods
//===========================================================================

func (t *Tx) RetrieveDashboardSetupBannerCounts() (*models.SetupDashboardBannerCounts, error) {
	return nil, errors.ErrNotImplemented
}

//===========================================================================
// Setup Banner Store Methods
//===========================================================================

func (s *Store) RetrieveDashboardSetupBannerCounts(context.Context) (*models.SetupDashboardBannerCounts, error) {
	return nil, errors.ErrNotImplemented
}
