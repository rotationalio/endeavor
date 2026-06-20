package mock_test

import (
	"context"
	"database/sql"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/errors"
	store "go.rtnl.ai/endeavor/pkg/storev2"
	"go.rtnl.ai/endeavor/pkg/storev2/mock"
	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal/conn"
)

// Verify that the mock backend works through the production store open and
// transaction paths.
func TestStoreBackend(t *testing.T) {
	st, err := store.Open("mock:///")
	require.NoError(t, err)

	var backend *mock.Store

	err = st.WithTx(context.Background(), nil, func(tx *store.Txn) error {
		agentStore, ok := tx.Tx.(store.AgentStore)
		require.True(t, ok)
		require.NotNil(t, agentStore)

		backend, ok = mock.FromTx(tx.Tx)
		require.True(t, ok)
		return nil
	})
	require.NoError(t, err)

	err = st.WithReadOnly(context.Background(), func(tx *store.Txn) error {
		_, ok := tx.Tx.(store.ProviderStore)
		require.True(t, ok)
		return nil
	})
	require.NoError(t, err)

	require.NotNil(t, backend)
	require.NoError(t, st.Close())

	backend.AssertCalls(t, mock.BeginTx, 2)     // 1 write, 1 read
	backend.AssertCalls(t, mock.BeginReadTx, 1) // delegates to BeginTx for 1 read above
	backend.AssertCalls(t, mock.Close, 1)
	backend.AssertNotCalled(t, mock.Exec)
}

// Verify write operations are blocked when the mock is configured as readonly.
func TestStoreReadOnlyWrites(t *testing.T) {
	st, err := store.Open("mock:///?readonly=true")
	require.NoError(t, err)

	var (
		backend       *mock.Store
		createAllowed bool
	)

	err = st.WithTx(context.Background(), nil, func(tx *store.Txn) error {
		var ok bool
		backend, ok = mock.FromTx(tx.Tx)
		require.True(t, ok)

		backend.OnCreateAgent = func(*models.Agent) (sql.Result, error) {
			createAllowed = true // ensure the callback is not called when callback is set
			return mockResult(1), nil
		}

		result, err := tx.CreateAgent(&models.Agent{})
		require.Nil(t, result)
		require.ErrorIs(t, err, errors.ErrReadOnly)
		return nil
	})
	require.NoError(t, err)
	require.NotNil(t, backend)
	require.NoError(t, st.Close())
	require.False(t, createAllowed, "create agent should be blocked when the mock is configured as readonly")

	backend.AssertNotCalled(t, mock.CreateAgent)
	backend.AssertNotCalled(t, mock.Exec)
}

// Verify transaction callbacks can be overridden without changing default behavior.
func TestTxOverrideCallbacks(t *testing.T) {
	st, err := mock.Open(nil)
	require.NoError(t, err)

	// Ensure the order of callbacks is deterministic.
	committed := 0
	rolledBack := 0
	order := 1
	st.OnCommit = func() error {
		committed = order
		order++
		return nil
	}
	st.OnRollback = func() error {
		rolledBack = order
		order++
		return nil
	}

	err = st.WithTx(context.Background(), nil, func(connTx conn.Tx) error {
		_, ok := mock.FromTx(connTx)
		require.True(t, ok)
		return nil
	})
	require.NoError(t, err)
	require.Equal(t, 1, committed)
	require.Equal(t, 2, rolledBack)

	st.AssertCalls(t, mock.WithTx, 1)
	st.AssertCalls(t, mock.BeginTx, 1)
	st.AssertCalls(t, mock.Commit, 1)
	st.AssertCalls(t, mock.Rollback, 1)
}

// Simulates a [sql.Result] for the mock store.
type mockResult int64

func (r mockResult) LastInsertId() (int64, error) {
	return int64(r), nil
}

func (r mockResult) RowsAffected() (int64, error) {
	return 1, nil
}
