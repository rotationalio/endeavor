package bolt_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.rtnl.ai/endeavor/pkg/store/bolt"
	"go.rtnl.ai/endeavor/pkg/store/dsn"
	"go.rtnl.ai/endeavor/pkg/store/models"
)

func TestTransaction(t *testing.T) {
	ctx := context.Background()

	d, err := dsn.Parse("bolt:///" + t.TempDir() + "/test.db")
	require.NoError(t, err, "failed to parse DSN for BoltDB")

	db, err := bolt.Open(d)
	require.NoError(t, err, "failed to open BoltDB for testing")

	agent := &models.Agent{
		Name:        "Agent",
		Description: "A test agent",
	}
	err = db.CreateAgent(ctx, agent)
	require.NoError(t, err, "failed to create test document")

	t.Run("ReadOnly", func(t *testing.T) {
		tx, err := db.Begin(false)
		require.NoError(t, err, "failed to begin read-only transaction")
		defer tx.Rollback()

		retrieved, err := tx.GetAgent(context.Background(), agent.ID)
		require.NoError(t, err, "failed to get agent in read-only transaction")
		require.Equal(t, agent.Name, retrieved.Name, "retrieved agent name does not match")
	})
}
