package governance

import (
	"encoding/json"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/ulid"
)

// Policy is a governance filter applied when fetching a provider catalog.
type Policy struct {
	ID          ulid.ULID       `json:"id"`
	Name        string          `json:"name"`
	PolicyType  enum.PolicyType `json:"policy_type"`
	Constraints json.RawMessage `json:"constraints"`
}
