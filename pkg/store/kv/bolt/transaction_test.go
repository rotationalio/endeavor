package bolt_test

import (
	"context"
	"testing"

	"github.com/rotationalio/endeavor/pkg/store/dsn"
	"github.com/rotationalio/endeavor/pkg/store/kv/bolt"
	"github.com/rotationalio/endeavor/pkg/store/models"
	"github.com/stretchr/testify/require"
)

func TestTransaction(t *testing.T) {
	ctx := context.Background()

	d, err := dsn.Parse("bolt:///" + t.TempDir() + "/test.db")
	require.NoError(t, err, "failed to parse DSN for BoltDB")

	db, err := bolt.Open(d)
	require.NoError(t, err, "failed to open BoltDB for testing")

	doc := &models.Document{
		Name:    "Test Document",
		Content: []byte("This is a test document."),
	}
	err = db.CreateDocument(ctx, doc)
	require.NoError(t, err, "failed to create test document")

	t.Run("ReadOnly", func(t *testing.T) {
		tx, err := db.Begin(false)
		require.NoError(t, err, "failed to begin read-only transaction")
		defer tx.Rollback()

		retrieved, err := tx.GetDocument(context.Background(), doc.ID)
		require.NoError(t, err, "failed to list documents in read-only transaction")
		require.Equal(t, retrieved.Content, doc.Content, "retrieved document content does not match original")
	})
}
