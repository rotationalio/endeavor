package postgres

import (
	"context"

	"go.rtnl.ai/endeavor/pkg/store/models"
	teltrace "go.rtnl.ai/endeavor/pkg/telemetry/tracing"
)

const (
	retrieveLLMCountSQL        = "SELECT COUNT(*) FROM llms_v1"
	retrieveTeamMemberCountSQL = "SELECT COUNT(*) FROM users_v1"
)

func (t *Tx) RetrieveDashboardSetupBannerCounts() (out *models.SetupDashboardBannerCounts, err error) {
	span, spanEnd := t.Span("retrieveDashboardSetupBannerCounts")
	defer func() { spanEnd("retrieved setup banner counts", err) }()

	out = &models.SetupDashboardBannerCounts{}

	if err = t.QueryRow(retrieveLLMCountSQL).Scan(&out.LLMCount); err != nil {
		return nil, dbe(err)
	}

	if err = t.QueryRow(retrieveTeamMemberCountSQL).Scan(&out.TeamMemberCount); err != nil {
		return nil, dbe(err)
	}

	span.SetAttributes(
		teltrace.EndeavorInt64("setup.llm_count", out.LLMCount),
		teltrace.EndeavorInt64("setup.team_member_count", out.TeamMemberCount),
	)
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
