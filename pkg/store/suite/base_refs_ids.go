package suite

import "go.rtnl.ai/ulid"

// Row IDs from suite/testdata/*/base_refs.sql. Scenario-specific fixture IDs belong
// in the test file that loads that fixture, not here.
var (
	ProviderID         ulid.ULID
	AgentID            ulid.ULID
	TaskID             ulid.ULID
	ModelID            ulid.ULID
	UserAID            ulid.ULID
	UserBID            ulid.ULID
	IntegrationID      ulid.ULID
	CategoryID         ulid.ULID
	EnvironmentID      ulid.ULID
	ExperimentID       ulid.ULID
	MetricID           ulid.ULID
	GenerationID       ulid.ULID
	TestCaseID         ulid.ULID
	TestCaseVersionID  ulid.ULID
	MCPPromptID        ulid.ULID
	MCPResourceID      ulid.ULID
	MCPToolID          ulid.ULID
	TaskVersionID      ulid.ULID
	MediaID            ulid.ULID
	CofferKeyID        ulid.ULID
	CofferKeyIDRotated ulid.ULID
	CofferSecretID     ulid.ULID
)

func init() {
	ProviderID, _ = ulid.UUID("00000000-0000-4000-8000-000000000011")
	AgentID, _ = ulid.UUID("00000000-0000-4000-8000-000000000012")
	TaskID, _ = ulid.UUID("00000000-0000-4000-8000-000000000013")
	ModelID, _ = ulid.UUID("00000000-0000-4000-8000-000000000014")
	UserAID, _ = ulid.UUID("00000000-0000-4000-8000-000000000015")
	UserBID, _ = ulid.UUID("00000000-0000-4000-8000-000000000016")
	IntegrationID, _ = ulid.UUID("00000000-0000-4000-8000-000000000017")
	CategoryID, _ = ulid.UUID("00000000-0000-4000-8000-000000000018")
	EnvironmentID, _ = ulid.UUID("00000000-0000-4000-8000-00000000001a")
	ExperimentID, _ = ulid.UUID("00000000-0000-4000-8000-00000000001b")
	MetricID, _ = ulid.UUID("00000000-0000-4000-8000-00000000001c")
	GenerationID, _ = ulid.UUID("00000000-0000-4000-8000-00000000001d")
	TestCaseID, _ = ulid.UUID("00000000-0000-4000-8000-00000000001e")
	TestCaseVersionID, _ = ulid.UUID("00000000-0000-4000-8000-00000000001f")
	MCPPromptID, _ = ulid.UUID("00000000-0000-4000-8000-000000000020")
	MCPResourceID, _ = ulid.UUID("00000000-0000-4000-8000-000000000021")
	MCPToolID, _ = ulid.UUID("00000000-0000-4000-8000-000000000022")
	TaskVersionID, _ = ulid.UUID("00000000-0000-4000-8000-000000000023")
	MediaID, _ = ulid.UUID("00000000-0000-4000-8000-000000000025")
	CofferKeyID, _ = ulid.UUID("00000000-0000-4000-8000-000000000026")
	CofferKeyIDRotated, _ = ulid.UUID("00000000-0000-4000-8000-000000000027")
	CofferSecretID, _ = ulid.UUID("00000000-0000-4000-8000-000000000028")
}
