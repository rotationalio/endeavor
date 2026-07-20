package coffer_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/coffer"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/mock"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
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
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	backend.OnListCofferKeys = func(filter.ListFilter) (tidal.Cursor[*models.CofferKey], error) {
		return mock.SliceCursor([]*models.CofferKey{}), nil
	}

	cfg := config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"": config.CofferKey(conftest.TestCofferDefaultPEM),
		},
	}
	require.NoError(t, cfg.Validate())

	err = coffer.Init(context.Background(), st, cfg)
	require.Error(t, err)
}

// TestInit_ok installs Default, DefaultJSON, and DefaultString accessors.
func TestInit_ok(t *testing.T) {
	coffer.ResetDefaultPurser()

	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)

	cfg := config.CofferConfig{
		Enabled: true,
		Keys: map[string]config.CofferKey{
			"": config.CofferKey(conftest.TestCofferDefaultPEM),
		},
	}
	require.NoError(t, cfg.Validate())

	wireMockKeys(t, backend, cfg)
	require.NoError(t, coffer.Init(context.Background(), st, cfg))

	p, ok := coffer.Default()
	require.True(t, ok)
	require.NotNil(t, p)

	j, ok := coffer.DefaultJSON()
	require.True(t, ok)
	require.NotNil(t, j)

	j2, ok := coffer.DefaultJSON()
	require.True(t, ok)
	require.Same(t, j, j2)

	s, ok := coffer.DefaultString()
	require.True(t, ok)
	require.NotNil(t, s)

	s2, ok := coffer.DefaultString()
	require.True(t, ok)
	require.Same(t, s, s2)
}
