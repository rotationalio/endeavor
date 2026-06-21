package models_test

import (
	"go.rtnl.ai/ulid"
)

var (
	fxProviderID        = mustFixtureULID("00000000-0000-4000-8000-000000000011")
	fxAgentID           = mustFixtureULID("00000000-0000-4000-8000-000000000012")
	fxTaskID            = mustFixtureULID("00000000-0000-4000-8000-000000000013")
	fxModelID           = mustFixtureULID("00000000-0000-4000-8000-000000000014")
	fxUserAID           = mustFixtureULID("00000000-0000-4000-8000-000000000015")
	fxUserBID           = mustFixtureULID("00000000-0000-4000-8000-000000000016")
	fxIntegrationID     = mustFixtureULID("00000000-0000-4000-8000-000000000017")
	fxCategoryID        = mustFixtureULID("00000000-0000-4000-8000-000000000018")
	fxEnvironmentID     = mustFixtureULID("00000000-0000-4000-8000-00000000001a")
	fxExperimentID      = mustFixtureULID("00000000-0000-4000-8000-00000000001b")
	fxMetricID          = mustFixtureULID("00000000-0000-4000-8000-00000000001c")
	fxGenerationID      = mustFixtureULID("00000000-0000-4000-8000-00000000001d")
	fxTestCaseID        = mustFixtureULID("00000000-0000-4000-8000-00000000001e")
	fxTestCaseVersionID = mustFixtureULID("00000000-0000-4000-8000-00000000001f")
	fxMCPPromptID       = mustFixtureULID("00000000-0000-4000-8000-000000000020")
	fxMCPResourceID     = mustFixtureULID("00000000-0000-4000-8000-000000000021")
	fxMCPToolID         = mustFixtureULID("00000000-0000-4000-8000-000000000022")
	fxTaskVersionID     = mustFixtureULID("00000000-0000-4000-8000-000000000023")
	fxMediaID           = mustFixtureULID("00000000-0000-4000-8000-000000000025")
	// Coffer key IDs can be any valid bytes, usually a public key fingerprint but
	// we'll use UUIDs to make things simpler.
	fxCofferKeyID        = mustFixtureULID("00000000-0000-4000-8000-000000000026")
	fxCofferKeyIDRotated = mustFixtureULID("00000000-0000-4000-8000-000000000027")
)

func mustFixtureULID(s string) ulid.ULID {
	id, err := ulid.UUID(s)
	if err != nil {
		panic(err)
	}
	return id
}
