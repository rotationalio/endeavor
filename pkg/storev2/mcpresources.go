package store

// Implements store and transaction operations for the MCPResource model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/crud"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListMCPResources(filter filter.ListFilter) (tidal.Cursor[*models.MCPResource], error) {
	if b, ok := tx.Tx.(MCPResourceStore); ok {
		return b.ListMCPResources(filter)
	}
	return crud.MCPResources.List(tx.Tx, filter)
}

func (tx *Txn) CreateMCPResource(resource *models.MCPResource) (sql.Result, error) {
	if b, ok := tx.Tx.(MCPResourceStore); ok {
		return b.CreateMCPResource(resource)
	}
	return crud.MCPResources.Create(tx.Tx, resource)
}

func (tx *Txn) RetrieveMCPResource(id ulid.ULID) (*models.MCPResource, error) {
	if b, ok := tx.Tx.(MCPResourceStore); ok {
		return b.RetrieveMCPResource(id)
	}
	return crud.MCPResources.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateMCPResource(resource *models.MCPResource) error {
	if b, ok := tx.Tx.(MCPResourceStore); ok {
		return b.UpdateMCPResource(resource)
	}
	return crud.MCPResources.Update(tx.Tx, resource)
}

func (tx *Txn) DeleteMCPResource(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(MCPResourceStore); ok {
		return b.DeleteMCPResource(id)
	}
	return crud.MCPResources.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListMCPResources(ctx context.Context, filter filter.ListFilter) (out []*models.MCPResource, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.MCPResource]
		if cursor, terr = tx.ListMCPResources(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateMCPResource(ctx context.Context, resource *models.MCPResource) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateMCPResource(resource)
		return err
	})
}

func (s *Store) RetrieveMCPResource(ctx context.Context, id ulid.ULID) (resource *models.MCPResource, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		resource, terr = tx.RetrieveMCPResource(id)
		return terr
	})
	return resource, err
}

func (s *Store) UpdateMCPResource(ctx context.Context, resource *models.MCPResource) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateMCPResource(resource)
	})
}

func (s *Store) DeleteMCPResource(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteMCPResource(id)
		return err
	})
}
