package config

import "go.rtnl.ai/ulid"

// ULID representing global usage metrics for the Endeavor dashboard. This ULID must be
// constant so the store knows how to update and retrieve these metrics. The timestamp
// in the ULID must be in the past to avoid conflicts with generated ULIDs.
var GlobalUsageMetricsID = ulid.MustParse("0000000000DASHB0ARDMETR1CS")
