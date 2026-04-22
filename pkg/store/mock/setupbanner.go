package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
)

//===========================================================================
// Setup banner Transaction methods
//===========================================================================

func (t *Tx) RetrieveDashboardSetupBannerCounts() (*models.SetupDashboardBannerCounts, error) {
	mustOn("OnRetrieveDashboardSetupBannerCounts", t.OnRetrieveDashboardSetupBannerCounts)
	return t.OnRetrieveDashboardSetupBannerCounts()
}

//===========================================================================
// Setup banner Store methods
//===========================================================================

func (s *Store) RetrieveDashboardSetupBannerCounts(ctx context.Context) (*models.SetupDashboardBannerCounts, error) {
	mustOn("OnRetrieveDashboardSetupBannerCounts", s.OnRetrieveDashboardSetupBannerCounts)
	return s.OnRetrieveDashboardSetupBannerCounts(ctx)
}
