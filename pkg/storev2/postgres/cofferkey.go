package postgres

const lockCofferTablesSQL = `LOCK TABLE coffer_keys, coffer_secrets IN ACCESS EXCLUSIVE MODE`

// LockCofferTables acquires ACCESS EXCLUSIVE locks on coffer_keys and coffer_secrets.
func (t *tx) LockCofferTables() error {
	_, err := t.Exec(lockCofferTablesSQL)
	return err
}
