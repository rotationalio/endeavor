package suite

import "go.rtnl.ai/ulid"

// Deterministic fixture row IDs shared with base_refs.sql.
var (
	ProviderID         = mustULID("00000000-0000-4000-8000-000000000011")
	AgentID            = mustULID("00000000-0000-4000-8000-000000000012")
	TaskID             = mustULID("00000000-0000-4000-8000-000000000013")
	ModelID            = mustULID("00000000-0000-4000-8000-000000000014")
	UserAID            = mustULID("00000000-0000-4000-8000-000000000015")
	UserBID            = mustULID("00000000-0000-4000-8000-000000000016")
	IntegrationID      = mustULID("00000000-0000-4000-8000-000000000017")
	CategoryID         = mustULID("00000000-0000-4000-8000-000000000018")
	EnvironmentID      = mustULID("00000000-0000-4000-8000-00000000001a")
	ExperimentID       = mustULID("00000000-0000-4000-8000-00000000001b")
	MetricID           = mustULID("00000000-0000-4000-8000-00000000001c")
	GenerationID       = mustULID("00000000-0000-4000-8000-00000000001d")
	TestCaseID         = mustULID("00000000-0000-4000-8000-00000000001e")
	TestCaseVersionID  = mustULID("00000000-0000-4000-8000-00000000001f")
	MCPPromptID        = mustULID("00000000-0000-4000-8000-000000000020")
	MCPResourceID      = mustULID("00000000-0000-4000-8000-000000000021")
	MCPToolID          = mustULID("00000000-0000-4000-8000-000000000022")
	TaskVersionID      = mustULID("00000000-0000-4000-8000-000000000023")
	MediaID            = mustULID("00000000-0000-4000-8000-000000000025")
	CofferKeyID        = mustULID("00000000-0000-4000-8000-000000000026")
	CofferKeyIDRotated = mustULID("00000000-0000-4000-8000-000000000027")
)

// mustULID parses a deterministic fixture ULID or panics.
func mustULID(s string) ulid.ULID {
	id, err := ulid.UUID(s)
	if err != nil {
		panic(err)
	}
	return id
}
