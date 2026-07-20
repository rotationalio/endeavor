package testdata

import "go.rtnl.ai/ulid"

// model_query_filter.sql
var (
	FilterProviderBID           ulid.ULID
	ModelFilterBaselineID       ulid.ULID
	ModelFilterRestrictedID     ulid.ULID
	ModelFilterProviderAID      ulid.ULID
	ModelFilterProviderBID      ulid.ULID
	ModelFilterAuthorAliceID    ulid.ULID
	ModelFilterAuthorBobID      ulid.ULID
	ModelFilterPublishedEarlyID ulid.ULID
	ModelFilterPublishedLateID  ulid.ULID
	ModelFilterTextTextID       ulid.ULID
	ModelFilterImageAudioID     ulid.ULID
	ModelFilterContextSmallID   ulid.ULID
	ModelFilterContextLargeID   ulid.ULID
	ModelFilterCheapID          ulid.ULID
	ModelFilterExpensiveID      ulid.ULID
	ModelFilterLimitsLowID      ulid.ULID
	ModelFilterLimitsHighID     ulid.ULID
	ModelFilterModeratedID      ulid.ULID
	ModelFilterUnmoderatedID    ulid.ULID
	ModelFilterAPIMockID        ulid.ULID
	ModelFilterAPICompletionsID ulid.ULID
	ModelFilterAuthAPIKeyID     ulid.ULID
	ModelFilterAuthTokenID      ulid.ULID
)

func init() {
	FilterProviderBID, _ = ulid.UUID("00000000-0000-4000-8000-000000000052")
	ModelFilterBaselineID, _ = ulid.UUID("00000000-0000-4000-8000-000000000060")
	ModelFilterRestrictedID, _ = ulid.UUID("00000000-0000-4000-8000-000000000061")
	ModelFilterProviderAID, _ = ulid.UUID("00000000-0000-4000-8000-000000000062")
	ModelFilterProviderBID, _ = ulid.UUID("00000000-0000-4000-8000-000000000063")
	ModelFilterAuthorAliceID, _ = ulid.UUID("00000000-0000-4000-8000-000000000064")
	ModelFilterAuthorBobID, _ = ulid.UUID("00000000-0000-4000-8000-000000000065")
	ModelFilterPublishedEarlyID, _ = ulid.UUID("00000000-0000-4000-8000-000000000066")
	ModelFilterPublishedLateID, _ = ulid.UUID("00000000-0000-4000-8000-000000000067")
	ModelFilterTextTextID, _ = ulid.UUID("00000000-0000-4000-8000-000000000068")
	ModelFilterImageAudioID, _ = ulid.UUID("00000000-0000-4000-8000-000000000069")
	ModelFilterContextSmallID, _ = ulid.UUID("00000000-0000-4000-8000-00000000006a")
	ModelFilterContextLargeID, _ = ulid.UUID("00000000-0000-4000-8000-00000000006b")
	ModelFilterCheapID, _ = ulid.UUID("00000000-0000-4000-8000-00000000006c")
	ModelFilterExpensiveID, _ = ulid.UUID("00000000-0000-4000-8000-00000000006d")
	ModelFilterLimitsLowID, _ = ulid.UUID("00000000-0000-4000-8000-00000000006e")
	ModelFilterLimitsHighID, _ = ulid.UUID("00000000-0000-4000-8000-00000000006f")
	ModelFilterModeratedID, _ = ulid.UUID("00000000-0000-4000-8000-000000000070")
	ModelFilterUnmoderatedID, _ = ulid.UUID("00000000-0000-4000-8000-000000000071")
	ModelFilterAPIMockID, _ = ulid.UUID("00000000-0000-4000-8000-000000000072")
	ModelFilterAPICompletionsID, _ = ulid.UUID("00000000-0000-4000-8000-000000000073")
	ModelFilterAuthAPIKeyID, _ = ulid.UUID("00000000-0000-4000-8000-000000000074")
	ModelFilterAuthTokenID, _ = ulid.UUID("00000000-0000-4000-8000-000000000075")
}
