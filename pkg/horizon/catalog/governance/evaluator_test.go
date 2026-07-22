package governance_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/catalog/governance"
)

func TestNewEvaluator(t *testing.T) {
	t.Run("InvalidPolicyType", func(t *testing.T) {
		_, err := governance.NewEvaluator(governance.Policy{
			PolicyType: enum.PolicyTypeUnknown,
		})
		require.Error(t, err)
	})
}
