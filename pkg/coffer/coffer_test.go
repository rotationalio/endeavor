package coffer_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	models "go.rtnl.ai/endeavor/pkg/store/models/v1"
)

// TestDefault_BeforeInit returns false when Init has not run.
func TestDefault_BeforeInit(t *testing.T) {
	coffer.ResetDefaultPurser()
	_, ok := coffer.Default()
	require.False(t, ok)
	_, ok = coffer.DefaultJSON()
	require.False(t, ok)
	_, ok = coffer.DefaultString()
	require.False(t, ok)
}

// TestInit_OpenKeyringRequiresKeys fails when the mock store has no key rows.
func TestInit_OpenKeyringRequiresKeys(t *testing.T) {
	coffer.ResetDefaultPurser()
	st, err := mock.Open(nil)
	require.NoError(t, err)
	st.OnListCofferKeys = func(context.Context) ([]*models.CofferKey, error) {
		return nil, nil
	}

	cfg := config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"": config.CofferKey(conftest.TestCofferDefaultPEMHex),
		},
	}
	require.NoError(t, cfg.Validate())

	err = coffer.Init(context.Background(), st, cfg)
	require.Error(t, err)
}

// TestInit_ok installs Default, DefaultJSON, and DefaultString accessors.
func TestInit_ok(t *testing.T) {
	coffer.ResetDefaultPurser()

	st, err := mock.Open(nil)
	require.NoError(t, err)

	cfg := config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"": config.CofferKey(conftest.TestCofferDefaultPEMHex),
		},
	}
	require.NoError(t, cfg.Validate())

	coffer.WireMockKeys(t, st, cfg)
	require.NoError(t, coffer.Init(context.Background(), st, cfg))

	p, ok := coffer.Default()
	require.True(t, ok)
	require.NotNil(t, p)

	j, ok := coffer.DefaultJSON()
	require.True(t, ok)
	require.NotNil(t, j)

	s, ok := coffer.DefaultString()
	require.True(t, ok)
	require.NotNil(t, s)
}
