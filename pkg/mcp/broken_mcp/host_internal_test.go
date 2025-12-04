package broken_mcp // Test(s) that must be performed in-package happen in here.

import (
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

// capabilityKey is an internal type and so are the related functions.
func TestCapabilityKey(t *testing.T) {
	testcases := []struct {
		IntegrationName string
		CapabilityName  string
	}{
		// MCP spec allowed characters tests:
		{
			IntegrationName: "integration",
			CapabilityName:  "capability",
		},
		{
			IntegrationName: "integration_name",
			CapabilityName:  "capability_name",
		},
		{
			IntegrationName: "integration-name",
			CapabilityName:  "capability-name",
		},
		{
			IntegrationName: "integration.name",
			CapabilityName:  "capability.name",
		},
		// MCP spec disallowed characters tests:
		{
			IntegrationName: "integration name",
			CapabilityName:  "capability name",
		},
		{
			IntegrationName: "integration[name]",
			CapabilityName:  "capability[name]",
		},
		{
			IntegrationName: "integration∫name",
			CapabilityName:  "capability∫name",
		},
	}

	for idx, tc := range testcases {
		integration := &models.Integration{
			Name: tc.IntegrationName,
		}
		key := getCapabilityKey(integration, tc.CapabilityName)
		require.Lenf(t, key, len(tc.IntegrationName)+len(tc.CapabilityName)+1, "test %d failed", idx)
		name := getCapabilityName(integration, key)
		require.Equalf(t, tc.CapabilityName, name, "test %d failed", idx)
	}
}
