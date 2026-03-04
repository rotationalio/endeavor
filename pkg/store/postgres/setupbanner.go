package postgres

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
)

const (
	retrieveLLMCountSQL        = "SELECT COUNT(*) FROM llms"
	retrieveTeamMemberCountSQL = "SELECT COUNT(*) FROM users"
)

func (t *Tx) RetrieveDashboardSetupBannerCounts() (out *models.SetupDashboardBannerCounts, err error) {
	_, spanClose := t.Span("retrieveDashboardSetupBannerCounts")
	defer func() { spanClose(err) }()

	out = &models.SetupDashboardBannerCounts{}

	if err = t.QueryRow(retrieveLLMCountSQL).Scan(&out.LLMCount); err != nil {
		return nil, dbe(err)
	}

	if err = t.QueryRow(retrieveTeamMemberCountSQL).Scan(&out.TeamMemberCount); err != nil {
		return nil, dbe(err)
	}

	return out, nil
}

//===========================================================================
// Setup Banner Store Methods
//===========================================================================

func (s *Store) RetrieveDashboardSetupBannerCounts(ctx context.Context) (out *models.SetupDashboardBannerCounts, err error) {
	var tx *Tx
	if tx, err = s.BeginTx(ctx, ReadOpts); err != nil {
		return nil, err
	}
	defer tx.Rollback()

	if out, err = tx.RetrieveDashboardSetupBannerCounts(); err != nil {
		return nil, err
	}

	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return out, nil
}
