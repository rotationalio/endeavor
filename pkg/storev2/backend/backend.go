// Package backend provides shared store and transaction wrappers for SQL-backed
// storev2 providers.
//
// Provider packages (for example sqlite and postgres) keep provider-specific
// connection and migration logic in their Open functions, then return a backend
// store with provider error mapping.
//
// Example provider Open usage:
//
//	func Open(uri *dsn.DSN) (*backend.Store, error) {
//		// provider-specific connect/migrate setup omitted
//		db, err := conn.Open(ctx, uri)
//		if err != nil {
//			return nil, err
//		}
//		// Wraps the database connection with provider error mapping function 'dbe'.
//		return backend.New(db, dbe), nil
//	}
//
// Example transaction usage:
//
//	err := db.WithTx(ctx, nil, func(tx conn.Tx) error {
//		_, err := tx.Exec("INSERT INTO widgets (name) VALUES (:name)", sql.Named("name", "demo"))
//		return err
//	})
package backend
