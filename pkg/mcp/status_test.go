package mcp_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/config"
	"go.rtnl.ai/endeavor/pkg/config/conftest"
	"go.rtnl.ai/endeavor/pkg/errors"
	clienttype "go.rtnl.ai/endeavor/pkg/horizon/client/type"
	"go.rtnl.ai/endeavor/pkg/mcp"
	"go.rtnl.ai/endeavor/pkg/store"
	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/ulid"
	"go.rtnl.ai/x/radish"
)

// TestPersistErrStatus_UnclassifiedPendingBecomesError verifies that calling
// persistErrStatus with an unclassified error when the integration is in
// "pending" status transitions the status to "error".
func TestPersistErrStatus_UnclassifiedPendingBecomesError(t *testing.T) {
	// Setup a context and integration ID for the test.
	ctx := context.Background()
	integrationID := ulid.MustParse("01ARZ3NDEKTSV4RRFFQ69G5FAV")

	// Setup a test row with a pending status.
	row := &models.Integration{
		BaseModel: tidal.BaseModel{ID: integrationID},
		Status:    clienttype.StatusPending,
		Name:      "persist-status-test",
	}

	// Setup a radish TaskManager with a single worker for use by the MCP gateway.
	qm, err := radish.New(radish.WithWorkers(1), radish.WithQueueSize(8))
	require.NoError(t, err)
	t.Cleanup(qm.Stop)

	// Setup a mock store, overriding atomic status update logic to update our test row.
	st, backend, err := store.OpenMock("mock:///")
	require.NoError(t, err)
	backend.OnAtomicUpdateIntegrationStatus = func(id ulid.ULID, expect, next clienttype.Status) error {
		if row.ID != id {
			return errors.ErrNotFound
		}
		if row.Status != expect {
			return errors.ErrCASFailed
		}
		row.Status = next
		return nil
	}

	// Set a basic config and initialize the MCP package with our mock store and queue.
	c := conftest.Config()
	require.NoError(t, config.Set(c))

	mcp.Initialize(st, qm)
	t.Cleanup(mcp.Shutdown)

	// Call persistErrStatus to simulate an unclassified error for a pending integration.
	_, _, perr := mcp.PersistErrStatusForTest(ctx, integrationID, errors.New("unclassified failure"), false)

	// Assert that no error is returned and that the integration status is now "error".
	require.NoError(t, perr)
	require.Equal(t, clienttype.StatusError, row.Status)
}
