package models

import (
	"database/sql"

	"go.rtnl.ai/tidal"
)

type SetupDashboardBannerCounts struct {
	LLMCount        int64
	TeamMemberCount int64
}

var _ tidal.Model = (*SetupDashboardBannerCounts)(nil)

//===========================================================================
// Database Methods
//===========================================================================

var setupDashboardBannerCountsFields = [2]string{
	"llm_count",
	"team_member_count",
}

func (s *SetupDashboardBannerCounts) Scan(op tidal.Operation, scanner tidal.Scanner) error {
	return scanner.Scan(
		&s.LLMCount,
		&s.TeamMemberCount,
	)
}

func (s *SetupDashboardBannerCounts) Fields(op tidal.Operation) []string {
	return setupDashboardBannerCountsFields[:]
}

func (s *SetupDashboardBannerCounts) Params(op tidal.Operation) []sql.NamedArg {
	return []sql.NamedArg{
		{Name: "llm_count", Value: s.LLMCount},
		{Name: "team_member_count", Value: s.TeamMemberCount},
	}
}
