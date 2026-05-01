package mock

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models/v1"
)

//===========================================================================
// Setup banner Transaction methods
//===========================================================================

func (t *Tx) RetrieveDashboardSetupBannerCounts() (*models.SetupDashboardBannerCounts, error) {
	t.incCall("RetrieveDashboardSetupBannerCounts")
	mustOn("OnRetrieveDashboardSetupBannerCounts", t.OnRetrieveDashboardSetupBannerCounts)
	return t.OnRetrieveDashboardSetupBannerCounts()
}

//===========================================================================
// Setup banner Store methods
//===========================================================================

func (s *Store) RetrieveDashboardSetupBannerCounts(ctx context.Context) (*models.SetupDashboardBannerCounts, error) {
	s.incCall("RetrieveDashboardSetupBannerCounts")
	fn, _ := s.takeOn("OnRetrieveDashboardSetupBannerCounts").(func(ctx context.Context) (*models.SetupDashboardBannerCounts, error))
	mustOn("OnRetrieveDashboardSetupBannerCounts", fn)
	return fn(ctx)
}
