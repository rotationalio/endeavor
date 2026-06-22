# Adding Backend-Specific Code to Store v2

Endeavor's `storev2` uses `tidal.CRUD` for standard SQL operations (INSERT, SELECT, UPDATE, DELETE). However, you can override these defaults with backend-specific implementations (e.g., highly optimized Postgres queries) using the interface fallback pattern.

## The Fallback Pattern

Top-level `Txn` methods check if the underlying database connection implements a specific interface (defined in `pkg/storev2/iface.go`). If it does, the backend implementation is used. If not, it falls back to the generic `tidal.CRUD` implementation.

```go
// Example from pkg/storev2/agents.go
func (tx *Txn) CreateAgent(agent *models.Agent) (sql.Result, error) {
 // 1. Check if the backend implements the interface
 if b, ok := tx.Tx.(AgentStore); ok {
  return b.CreateAgent(agent) // Use backend-specific code
 }
 // 2. Fallback to generic tidal.CRUD
 return agents.Create(tx.Tx, agent)
}
```

This pattern is how the mock backend works to allow us to easily mock specific database interface methods without actually needing a database for the tests.

## How to Implement a Backend Override

The provider packages (`postgres` and `sqlite`) are already set up with `Store` and `tx` wrappers that intercept transaction creation.

To write custom logic for a specific database (e.g., Postgres), you simply add the method to the provider's `tx` struct so that it satisfies the interface. Please note that there may be more logic involved than simply running some SQL statements, such as updating a related row, modifying the input, or something else.

**Note**: Remember that you have to implement all of the methods defined by the interface to satisfy it. Keep interfaces reasonably small, e.g. separate Model CRUD interfaces and "special actions" interfaces so that it is not onerous to implement all of the required interfaces for custom logic.

### Example: Overriding CreateAgent for Postgres

In `pkg/storev2/postgres/tx.go` (or a new file like `pkg/storev2/postgres/agents.go`), implement the `AgentStore` interface method on the `tx` struct:

```go
package postgres

import (
 "database/sql"
 "go.rtnl.ai/endeavor/pkg/storev2/models"
)

// Implement the CreateAgent method from the AgentStore interface
func (t *tx) CreateAgent(agent *models.Agent) (sql.Result, error) {
 // Custom Postgres-specific SQL goes here
 return t.Exec("INSERT INTO agents ...")
}
```

### Result

When `store.WithTx` is called, it uses the `postgres.Store` to begin the transaction, returning the `postgres.tx`. When `tx.CreateAgent()` is called, the type assertion `tx.Tx.(AgentStore)` succeeds, and your custom Postgres code executes. Methods you haven't implemented will safely fall back to the `tidal.CRUD` defaults.
