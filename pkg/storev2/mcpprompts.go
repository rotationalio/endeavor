package store

// Implements store and transaction operations for the MCPPrompt model.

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

func (tx *Txn) ListMCPPrompts(filter filter.ListFilter) (tidal.Cursor[*models.MCPPrompt], error) {
	if b, ok := tx.Tx.(MCPPromptStore); ok {
		return b.ListMCPPrompts(filter)
	}
	return crud.MCPPrompts.List(tx.Tx, filter)
}

func (tx *Txn) CreateMCPPrompt(prompt *models.MCPPrompt) (sql.Result, error) {
	if b, ok := tx.Tx.(MCPPromptStore); ok {
		return b.CreateMCPPrompt(prompt)
	}
	return crud.MCPPrompts.Create(tx.Tx, prompt)
}

func (tx *Txn) RetrieveMCPPrompt(id ulid.ULID) (*models.MCPPrompt, error) {
	if b, ok := tx.Tx.(MCPPromptStore); ok {
		return b.RetrieveMCPPrompt(id)
	}
	return crud.MCPPrompts.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateMCPPrompt(prompt *models.MCPPrompt) error {
	if b, ok := tx.Tx.(MCPPromptStore); ok {
		return b.UpdateMCPPrompt(prompt)
	}
	return crud.MCPPrompts.Update(tx.Tx, prompt)
}

func (tx *Txn) DeleteMCPPrompt(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(MCPPromptStore); ok {
		return b.DeleteMCPPrompt(id)
	}
	return crud.MCPPrompts.Delete(tx.Tx, sql.Named("id", id))
}

//===========================================================================
// Store Methods
//===========================================================================

func (s *Store) ListMCPPrompts(ctx context.Context, filter filter.ListFilter) (out []*models.MCPPrompt, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.MCPPrompt]
		if cursor, terr = tx.ListMCPPrompts(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateMCPPrompt(ctx context.Context, prompt *models.MCPPrompt) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateMCPPrompt(prompt)
		return err
	})
}

func (s *Store) RetrieveMCPPrompt(ctx context.Context, id ulid.ULID) (prompt *models.MCPPrompt, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		prompt, terr = tx.RetrieveMCPPrompt(id)
		return terr
	})
	return prompt, err
}

func (s *Store) UpdateMCPPrompt(ctx context.Context, prompt *models.MCPPrompt) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateMCPPrompt(prompt)
	})
}

func (s *Store) DeleteMCPPrompt(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteMCPPrompt(id)
		return err
	})
}
