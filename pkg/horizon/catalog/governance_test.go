package catalog_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"go.rtnl.ai/endeavor/pkg/enum"
	"go.rtnl.ai/endeavor/pkg/horizon/catalog"
	"go.rtnl.ai/endeavor/pkg/horizon/catalog/governance"
	"go.rtnl.ai/ulid"
)

func TestApplyPolicies(t *testing.T) {
	policy := governance.Policy{
		ID:          ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV"),
		Name:        "exclude MIT",
		PolicyType:  enum.PolicyTypeLicense,
		Constraints: []byte(`{"excludes": ["MIT"]}`),
	}

	model := catalog.Model{License: "MIT"}
	require.NoError(t, catalog.ApplyPolicies(&model, policy))
	require.True(t, model.Restricted)
	require.Equal(t, []governance.Policy{policy}, model.Policies)
}

func TestApplyAll(t *testing.T) {
	policy := governance.Policy{
		ID:          ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV"),
		Name:        "MIT only",
		PolicyType:  enum.PolicyTypeLicense,
		Constraints: []byte(`{"includes": ["MIT"]}`),
	}

	models := []catalog.Model{
		{Slug: "allowed", License: "MIT"},
		{Slug: "restricted", License: "commercial"},
	}

	out, err := catalog.ApplyAll(models, policy)
	require.NoError(t, err)
	require.False(t, out[0].Restricted)
	require.Empty(t, out[0].Policies)
	require.True(t, out[1].Restricted)
	require.Equal(t, []governance.Policy{policy}, out[1].Policies)
}
