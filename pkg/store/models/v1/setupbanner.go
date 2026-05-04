package models

type SetupDashboardBannerCounts struct {
	LLMCount        int64
	TeamMemberCount int64
}

//===========================================================================
// Database Methods
//===========================================================================

func (s *SetupDashboardBannerCounts) Scan(scanner Scanner) error {
	return scanner.Scan(
		&s.LLMCount,
		&s.TeamMemberCount,
	)
}
