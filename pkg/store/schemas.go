package store

// Implements store and transaction operations for the Schema model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/store/crud"

	"go.rtnl.ai/endeavor/pkg/store/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
)

const (
	schemaTable = "schemas"
)

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListSchemas(filter filter.ListFilter) (tidal.Cursor[*models.Schema], error) {
	if b, ok := tx.Tx.(SchemaStore); ok {
		return b.ListSchemas(filter)
	}
	return crud.Schemas.List(tx.Tx, filter)
}

func (tx *Txn) CreateSchema(schema *models.Schema) (sql.Result, error) {
	var err error
	if b, ok := tx.Tx.(SchemaStore); ok {
		return b.CreateSchema(schema)
	}

	if schema.Slug, err = tx.uniqueSlug(schema.Name, schema.Slug, schemaTable, schema.ID); err != nil {
		return nil, err
	}

	return crud.Schemas.Create(tx.Tx, schema)
}

// RetrieveSchema retrieves a schema row by its ULID.
func (tx *Txn) RetrieveSchema(ulidOrSlug any) (_ *models.Schema, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(SchemaStore); ok {
		return b.RetrieveSchema(arg)
	}
	return crud.Schemas.Retrieve(tx.Tx, arg)
}

func (tx *Txn) UpdateSchema(schema *models.Schema) (err error) {
	if b, ok := tx.Tx.(SchemaStore); ok {
		return b.UpdateSchema(schema)
	}

	if schema.Slug, err = tx.uniqueSlug(schema.Name, schema.Slug, schemaTable, schema.ID); err != nil {
		return err
	}
	return crud.Schemas.Update(tx.Tx, schema)
}

func (tx *Txn) DeleteSchema(ulidOrSlug any) (_ sql.Result, err error) {
	var arg sql.NamedArg
	if arg, err = argumentFromID(ulidOrSlug); err != nil {
		return nil, err
	}

	if b, ok := tx.Tx.(SchemaStore); ok {
		return b.DeleteSchema(arg)
	}
	return crud.Schemas.Delete(tx.Tx, arg)
}

//===========================================================================
// Store Methods
//===========================================================================

// TODO: have the ListSchemas method return a tidal.Page[*models.Schema] so that
// we can close the transaction and do a complete read of the tidal page. For
// now, we just return the list of schemas.
func (s *Store) ListSchemas(ctx context.Context, filter filter.ListFilter) (out []*models.Schema, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		var cursor tidal.Cursor[*models.Schema]
		if cursor, terr = tx.ListSchemas(filter); terr != nil {
			return terr
		}
		defer cursor.CloseRows()
		out, terr = cursor.List()
		return terr
	})
	return out, err
}

func (s *Store) CreateSchema(ctx context.Context, schema *models.Schema) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.CreateSchema(schema)
		return err
	})
}

// RetrieveSchema retrieves a schema row by its ULID.
func (s *Store) RetrieveSchema(ctx context.Context, ulidOrSlug any) (schema *models.Schema, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		schema, terr = tx.RetrieveSchema(ulidOrSlug)
		return terr
	})
	return schema, err
}

func (s *Store) UpdateSchema(ctx context.Context, schema *models.Schema) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateSchema(schema)
	})
}

func (s *Store) DeleteSchema(ctx context.Context, ulidOrSlug any) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteSchema(ulidOrSlug)
		return err
	})
}
