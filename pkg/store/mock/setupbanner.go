package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
)

//===========================================================================
// Setup Banner Transaction Methods
//===========================================================================

func (t *Tx) RetrieveDashboardSetupBannerCounts() (*models.SetupDashboardBannerCounts, error) {
	return nil, nil
}

//===========================================================================
// Setup Banner Store Methods
//===========================================================================

func (s *Store) RetrieveDashboardSetupBannerCounts(context.Context) (*models.SetupDashboardBannerCounts, error) {
	return nil, nil
}
