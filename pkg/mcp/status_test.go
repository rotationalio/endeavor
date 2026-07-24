package mcp_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/errors"
	"go.rtnl.ai/endeavor/pkg/horizon/client/types"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
)

// TestPersistErrStatus_UnclassifiedPendingBecomesError verifies that calling
// persistErrStatus with an unclassified error when the integration is in
// "pending" status transitions the status to "error".
func TestPersistErrStatus_UnclassifiedPendingBecomesError(t *testing.T) {
	ctx := context.Background()
	integrationID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")

	row := &models.Integration{
		BaseModel: tidal.BaseModel{ID: integrationID},
		Status:    types.StatusPending,
		Name:      "persist-status-test",
	}

	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	backend.OnAtomicUpdateIntegrationStatus = func(id ulid.ULID, expect, next types.Status) error {
		if row.ID != id {
			return errors.ErrNotFound
		}
		if row.Status != expect {
			return errors.ErrCASFailed
		}
		row.Status = next
		return nil
	}

	c := conftest.Config()
	require.NoError(t, config.Set(c))

	conftest.InstallDaikon(t, config.MockDaikonConfig(), false, nil)
	mcp.Initialize(st)
	t.Cleanup(mcp.Shutdown)

	_, _, perr := mcp.PersistErrStatusForTest(ctx, integrationID, errors.New("unclassified failure"), false)

	require.NoError(t, perr)
	require.Equal(t, types.StatusError, row.Status)
}
