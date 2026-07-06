package store

// Implements store and transaction operations for the Schema model.

import (
	"context"
	"database/sql"

	"go.rtnl.ai/endeavor/pkg/storev2/models"
	"go.rtnl.ai/tidal"
	"go.rtnl.ai/tidal/filter"
	"go.rtnl.ai/ulid"
)

var schemas *tidal.CRUD[*models.Schema] = tidal.New[*models.Schema]("schemas")

//===========================================================================
// SQL Statements
//===========================================================================

// None defined yet.

//===========================================================================
// Txn Methods
//===========================================================================

func (tx *Txn) ListSchemas(filter filter.ListFilter) (tidal.Cursor[*models.Schema], error) {
	if b, ok := tx.Tx.(SchemaStore); ok {
		return b.ListSchemas(filter)
	}
	return schemas.List(tx.Tx, filter)
}

func (tx *Txn) CreateSchema(schema *models.Schema) (sql.Result, error) {
	var err error
	if b, ok := tx.Tx.(SchemaStore); ok {
		return b.CreateSchema(schema)
	}

	if schema.Slug, err = tx.uniqueSlug(schema.Name, schema.Slug, "schemas"); err != nil {
		return nil, err
	}

	return schemas.Create(tx.Tx, schema)
}

// RetrieveSchema retrieves a schema row by its ULID.
func (tx *Txn) RetrieveSchema(id ulid.ULID) (*models.Schema, error) {
	if b, ok := tx.Tx.(SchemaStore); ok {
		return b.RetrieveSchema(id)
	}
	return schemas.Retrieve(tx.Tx, sql.Named("id", id))
}

func (tx *Txn) UpdateSchema(schema *models.Schema) error {
	var err error
	if b, ok := tx.Tx.(SchemaStore); ok {
		return b.UpdateSchema(schema)
	}

	if schema.Slug, err = tx.uniqueSlug(schema.Name, schema.Slug, "schemas"); err != nil {
		return err
	}

	return schemas.Update(tx.Tx, schema)
}

func (tx *Txn) DeleteSchema(id ulid.ULID) (sql.Result, error) {
	if b, ok := tx.Tx.(SchemaStore); ok {
		return b.DeleteSchema(id)
	}
	return schemas.Delete(tx.Tx, sql.Named("id", id))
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
func (s *Store) RetrieveSchema(ctx context.Context, id ulid.ULID) (schema *models.Schema, err error) {
	err = s.WithReadOnly(ctx, func(tx *Txn) (terr error) {
		schema, terr = tx.RetrieveSchema(id)
		return terr
	})
	return schema, err
}

func (s *Store) UpdateSchema(ctx context.Context, schema *models.Schema) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		return tx.UpdateSchema(schema)
	})
}

func (s *Store) DeleteSchema(ctx context.Context, id ulid.ULID) error {
	return s.WithTx(ctx, nil, func(tx *Txn) error {
		_, err := tx.DeleteSchema(id)
		return err
	})
}
